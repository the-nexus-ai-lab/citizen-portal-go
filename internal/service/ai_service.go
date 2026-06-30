package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode"

	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// ─── Types ───

type ImproveResult struct {
	ProcessedText string   `json:"processedText"`
	Category      string   `json:"category"`
	Subcategory   string   `json:"subcategory,omitempty"`
	Metadata      []string `json:"metadata"`
	Confidence    float64  `json:"confidence"`
	ModelUsed     string   `json:"modelUsed"`
	Remaining     int      `json:"remainingImprovements"`
	MaxSession    int      `json:"maxImprovements"`
}

type AiService struct {
	sessions     sync.Map // sessionID -> remaining improvements
	maxPerSession int
	deepSeekKey  string
	geminiKey    string
	httpClient   *http.Client
}

func NewAiService(maxPerSession int) *AiService {
	return &AiService{
		maxPerSession: maxPerSession,
		deepSeekKey:   os.Getenv("DEEPSEEK_API_KEY"),
		geminiKey:     os.Getenv("GEMINI_API_KEY"),
		httpClient:    &http.Client{Timeout: 15 * time.Second},
	}
}

// ─── Public API ───

func (s *AiService) Improve(text, sessionID string) *ImproveResult {
	val, _ := s.sessions.LoadOrStore(sessionID, s.maxPerSession)
	remaining := val.(int)

	result := s.process(text)

	if remaining <= 0 {
		result.ProcessedText = ""
		result.Remaining = 0
		return result
	}
	s.sessions.Store(sessionID, remaining-1)
	result.Remaining = remaining - 1
	result.MaxSession = s.maxPerSession
	return result
}

func (s *AiService) GetRemaining(sessionID string) int {
	val, ok := s.sessions.Load(sessionID)
	if !ok {
		return s.maxPerSession
	}
	return val.(int)
}

// ─── Processing Pipeline ───

func (s *AiService) process(text string) *ImproveResult {
	// Try DeepSeek first (cheapest API, ~$0.14/M tokens)
	if s.deepSeekKey != "" {
		result := s.callDeepSeek(text)
		if result != nil {
			return result
		}
	}

	// Try Gemini as fallback (free tier available, very cheap)
	if s.geminiKey != "" {
		result := s.callGemini(text)
		if result != nil {
			return result
		}
	}

	// Heuristic fallback (always works, zero cost)
	return s.heuristicProcess(text)
}

// ─── DeepSeek API ───

type deepSeekMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type deepSeekRequest struct {
	Model       string             `json:"model"`
	Messages    []deepSeekMessage  `json:"messages"`
	MaxTokens   int                `json:"max_tokens"`
	Temperature float64            `json:"temperature"`
}

type deepSeekChoice struct {
	Message deepSeekMessage `json:"message"`
}

type deepSeekResponse struct {
	Choices []deepSeekChoice `json:"choices"`
}

func (s *AiService) callDeepSeek(text string) *ImproveResult {
	prompt := `You are a civic engagement assistant. Help citizens write constructive proposals for their municipality.

For each input, do THREE things:
1. Rewrite the text to be constructive, clear, and specific. Remove negativity, complaints, and vague language.
2. Classify into exactly one category from: infraestructuras, limpieza_urban, seguridad, transporte, educacion_cultura, deporte_ocio, salud_servicios_sociales, comercio_empleo, medio_ambiente, participacion, otros.
3. Choose a subcategory if relevant (e.g. "alumbrado", "aceras", "parques", "colegios", "transporte_publico", "recogida_residuos", "seguridad_ciudadana", "empleo", "cultura", "deportes", "medio_ambiente", "participacion_ciudadana", "servicios_sociales", "comercio_local", "otros").
4. Extract relevant metadata tags from: requires_location, urgent, requires_budget, community_impact, maintenance, new_infrastructure, safety_concern, environmental.

Respond with ONLY this JSON (no markdown, no explanation):
{"processedText":"...","category":"...","subcategory":"...","metadata":["..."],"confidence":0.95}`

	req := deepSeekRequest{
		Model: "deepseek-chat",
		Messages: []deepSeekMessage{
			{Role: "system", Content: prompt},
			{Role: "user", Content: text},
		},
		MaxTokens:   400,
		Temperature: 0.6,
	}

	body, _ := json.Marshal(req)
	httpReq, err := http.NewRequest("POST", "https://api.deepseek.com/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil
	}
	httpReq.Header.Set("Authorization", "Bearer "+s.deepSeekKey)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(httpReq)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil
	}

	respBody, _ := io.ReadAll(resp.Body)
	var dsResp deepSeekResponse
	if err := json.Unmarshal(respBody, &dsResp); err != nil || len(dsResp.Choices) == 0 {
		return nil
	}

	content := dsResp.Choices[0].Message.Content
	return parseAIJSON(content, text, "deepseek/deepseek-chat")
}

// ─── Gemini API ───

type geminiContent struct {
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text string `json:"text"`
}

type geminiRequest struct {
	Contents         []geminiContent    `json:"contents"`
	GenerationConfig geminiGenConfig    `json:"generationConfig"`
}

type geminiGenConfig struct {
	Temperature     float64 `json:"temperature"`
	MaxOutputTokens int     `json:"maxOutputTokens"`
}

type geminiCandidate struct {
	Content geminiContent `json:"content"`
}

type geminiResponse struct {
	Candidates []geminiCandidate `json:"candidates"`
}

func (s *AiService) callGemini(text string) *ImproveResult {
	prompt := `You are a civic engagement assistant. Help citizens write constructive proposals for their municipality.

For each input, do THREE things:
1. Rewrite the text to be constructive, clear, and specific.
2. Classify into exactly one category from: infraestructuras, limpieza_urban, seguridad, transporte, educacion_cultura, deporte_ocio, salud_servicios_sociales, comercio_empleo, medio_ambiente, participacion, otros.
3. Choose a subcategory if relevant.
4. Extract relevant metadata tags from: requires_location, urgent, requires_budget, community_impact, maintenance, new_infrastructure, safety_concern, environmental.

Respond with ONLY this JSON (no markdown):
{"processedText":"...","category":"...","subcategory":"...","metadata":["..."],"confidence":0.95}

Text to process: ` + text

	req := geminiRequest{
		Contents: []geminiContent{
			{Parts: []geminiPart{{Text: prompt}}},
		},
		GenerationConfig: geminiGenConfig{
			Temperature:     0.6,
			MaxOutputTokens: 400,
		},
	}

	body, _ := json.Marshal(req)
	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/gemini-2.0-flash:generateContent?key=%s", s.geminiKey)

	httpReq, err := http.NewRequest("POST", url, bytes.NewReader(body))
	if err != nil {
		return nil
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(httpReq)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		// Try gemini-1.5-flash as cheaper alternative
		url2 := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/gemini-1.5-flash:generateContent?key=%s", s.geminiKey)
		httpReq2, _ := http.NewRequest("POST", url2, bytes.NewReader(body))
		httpReq2.Header.Set("Content-Type", "application/json")
		resp2, err2 := s.httpClient.Do(httpReq2)
		if err2 != nil || resp2.StatusCode != 200 {
			if resp2 != nil {
				resp2.Body.Close()
			}
			return nil
		}
		defer resp2.Body.Close()
		resp = resp2
	}

	respBody, _ := io.ReadAll(resp.Body)
	var gResp geminiResponse
	if err := json.Unmarshal(respBody, &gResp); err != nil || len(gResp.Candidates) == 0 {
		return nil
	}

	content := ""
	for _, p := range gResp.Candidates[0].Content.Parts {
		content += p.Text
	}
	return parseAIJSON(content, text, "gemini/gemini-flash")
}

// ─── JSON Parser ───

var jsonBlockRegex = regexp.MustCompile("```(?:json)?\\s*\\n?(\\{.*?\\})\\s*```")
var jsonObjRegex = regexp.MustCompile("\\{.*\"processedText\".*\\}")

func parseAIJSON(content, rawText, model string) *ImproveResult {
	// Try extracting from code block, then from raw JSON
	for _, re := range []*regexp.Regexp{jsonBlockRegex, jsonObjRegex} {
		m := re.FindString(content)
		if m == "" {
			continue
		}
		// Clean up markdown code fences
		m = strings.TrimPrefix(m, "```json")
		m = strings.TrimPrefix(m, "```")
		m = strings.TrimSuffix(m, "```")
		m = strings.TrimSpace(m)

		var result struct {
			ProcessedText string   `json:"processedText"`
			Category      string   `json:"category"`
			Subcategory   string   `json:"subcategory"`
			Metadata      []string `json:"metadata"`
			Confidence    float64  `json:"confidence"`
		}
		if err := json.Unmarshal([]byte(m), &result); err != nil {
			continue
		}
		if result.ProcessedText == "" {
			continue
		}
		if result.Metadata == nil {
			result.Metadata = []string{}
		}

		// Validate category
		valid := false
		for _, c := range categories {
			if result.Category == c {
				valid = true
				break
			}
		}
		if !valid {
			result.Category = "otros"
		}
		if result.Confidence <= 0 {
			result.Confidence = 0.85
		}

		return &ImproveResult{
			ProcessedText: result.ProcessedText,
			Category:      result.Category,
			Subcategory:   result.Subcategory,
			Metadata:      result.Metadata,
			Confidence:    result.Confidence,
			ModelUsed:     model,
		}
	}

	return nil
}

// ─── Heuristic Processing (zero-cost fallback) ───

func (s *AiService) heuristicProcess(text string) *ImproveResult {
	return &ImproveResult{
		ProcessedText: processText(text),
		Category:      classifyCategory(text),
		Subcategory:   classifySubcategory(text, classifyCategory(text)),
		Metadata:      extractMetadata(text),
		Confidence:    0.6 + rand.Float64()*0.15,
		ModelUsed:     "heuristic",
	}
}

func processText(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	if len(text) == 0 {
		return text
	}
	r := []rune(text)
	r[0] = unicode.ToUpper(r[0])
	text = string(r)
	if !strings.HasSuffix(text, ".") && !strings.HasSuffix(text, "!") && !strings.HasSuffix(text, "?") {
		text += "."
	}
	return text
}

var categories = []string{
	"infraestructuras", "limpieza_urban", "seguridad",
	"transporte", "educacion_cultura", "deporte_ocio",
	"salud_servicios_sociales", "comercio_empleo",
	"medio_ambiente", "participacion", "otros",
}

var categoryKeywords = map[string][]string{
	"infraestructuras":       {"acera", "asfalto", "calle", "farola", "puente", "semáforo", "alcantarillado", "iluminación", "bache", "pavimento"},
	"limpieza_urban":         {"basura", "limpi", "residuo", "recogida", "vertedero", "contenedor", "suci", "poda", "jardín"},
	"seguridad":              {"policía", "seguridad", "delincuencia", "robo", "asalto", "vigilancia", "cámaras", "patrulla"},
	"transporte":             {"autobús", "bus", "transporte", "parada", "carril bici", "aparcamiento", "tráfico", "bicicleta"},
	"educacion_cultura":      {"colegio", "escuela", "biblioteca", "educación", "cultural", "cultura", "taller", "museo"},
	"deporte_ocio":           {"deporte", "polideportivo", "parque", "jardín", "zona verde", "cancha", "piscina", "gimnasio"},
	"salud_servicios_sociales": {"salud", "centro médico", "hospital", "ambulatorio", "sociales", "tercera edad", "discapacidad", "sanidad"},
	"comercio_empleo":        {"empleo", "comercio", "mercado", "trabajo", "paro", "emprend", "negocio", "tienda"},
	"medio_ambiente":         {"reciclaje", "árbol", "plantar", "contaminación", "energía", "renovable", "sostenible", "cambio climático"},
	"participacion":          {"votar", "participación", "consulta", "presupuesto participativo", "propuesta", "decisión"},
}

var subcategoryKeywords = map[string]map[string][]string{
	"infraestructuras": {
		"alumbrado":      {"farola", "iluminación", "luz", "alumbrado"},
		"aceras":         {"acera", "accesibilidad", "pavimento", "bache"},
		"calzada":        {"calzada", "asfalto", "carril", "señalización"},
		"saneamiento":    {"alcantarillado", "tubería", "drenaje", "pluvial"},
	},
	"limpieza_urban": {
		"recogida_residuos": {"basura", "contenedor", "recogida", "residuo"},
		"limpieza_viaria":   {"limpieza", "barrido", "baldeo"},
		"jardines":          {"poda", "jardín", "parterre", "zona verde"},
	},
	"seguridad": {
		"seguridad_ciudadana": {"policía", "patrulla", "vigilancia", "delincuencia"},
		"trafico":             {"semáforo", "paso peatón", "velocidad", "atropello"},
	},
	"transporte": {
		"transporte_publico":  {"autobús", "bus", "parada", "metro", "tranvía"},
		"movilidad_sostenible": {"bici", "bicicleta", "carril bici", "peatonal"},
		"aparcamiento":        {"aparcamiento", "parking", "estacionamiento"},
	},
	"deporte_ocio": {
		"parques_jardines": {"parque", "jardín", "banco", "zona verde"},
		"instalaciones":    {"polideportivo", "cancha", "piscina", "gimnasio", "pista"},
	},
}

func classifyCategory(text string) string {
	text = strings.ToLower(text)
	text = removeAccents(text)

	bestCat := "otros"
	bestScore := 0

	for cat, keywords := range categoryKeywords {
		score := 0
		for _, kw := range keywords {
			if strings.Contains(text, removeAccents(strings.ToLower(kw))) {
				score++
			}
		}
		if score > bestScore {
			bestScore = score
			bestCat = cat
		}
	}
	return bestCat
}

func classifySubcategory(text, category string) string {
	text = strings.ToLower(text)
	text = removeAccents(text)

	subMap, ok := subcategoryKeywords[category]
	if !ok {
		return ""
	}

	bestSub := ""
	bestScore := 0
	for sub, keywords := range subMap {
		score := 0
		for _, kw := range keywords {
			if strings.Contains(text, removeAccents(strings.ToLower(kw))) {
				score++
			}
		}
		if score > bestScore {
			bestScore = score
			bestSub = sub
		}
	}
	return bestSub
}

var metadataKeywords = map[string][]string{
	"requires_location":   {"ubicación", "localización", "sitio", "lugar", "zona", "barrio", "calle "},
	"urgent":             {"urgente", "emergencia", "peligro", "riesgo", "inminente", "accidente"},
	"requires_budget":    {"presupuesto", "coste", "gasto", "inversión", "financiación", "subvención"},
	"community_impact":   {"vecinos", "comunidad", "todos", "barrio", "pueblo", "ciudad", "colectivo"},
	"maintenance":        {"mantenimiento", "reparar", "arreglar", "avería", "roto", "estropeado"},
	"new_infrastructure": {"nuevo", "construir", "instalar", "crear", "montar", "poner"},
	"safety_concern":     {"seguridad", "peligroso", "accidente", "atropello", "visibilidad"},
	"environmental":      {"medio ambiente", "ecológico", "sostenible", "verde", "reciclaje", "árboles"},
}

func extractMetadata(text string) []string {
	text = strings.ToLower(text)
	var tags []string
	for tag, keywords := range metadataKeywords {
		for _, kw := range keywords {
			if strings.Contains(text, kw) {
				tags = append(tags, tag)
				break
			}
		}
	}
	if tags == nil {
		tags = []string{}
	}
	return tags
}

func removeAccents(s string) string {
	t := transform.Chain(norm.NFD, transform.RemoveFunc(func(r rune) bool {
		return unicode.Is(unicode.Mn, r)
	}), norm.NFC)
	result, _, _ := transform.String(t, s)
	return result
}
