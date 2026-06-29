package service

import (
	"math/rand"
	"strings"
	"sync"
	"unicode"

	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

type AiService struct {
	sessions sync.Map // sessionID -> remaining improvements
	maxPerSession int
}

func NewAiService(maxPerSession int) *AiService {
	return &AiService{maxPerSession: maxPerSession}
}

type ImproveResult struct {
	ProcessedText string   `json:"processedText"`
	Category      string   `json:"category"`
	Metadata      []string `json:"metadata"`
	Confidence    float64  `json:"confidence"`
	ModelUsed     string   `json:"modelUsed"`
	Remaining     int      `json:"remainingImprovements"`
	MaxSession    int      `json:"maxImprovements"`
}

func (s *AiService) Improve(text, sessionID string) *ImproveResult {
	// Track rate limiting
	val, _ := s.sessions.LoadOrStore(sessionID, s.maxPerSession)
	remaining := val.(int)

	result := &ImproveResult{
		ProcessedText: processText(text),
		Category:      classifyCategory(text),
		Metadata:      extractMetadata(text),
		Confidence:    0.75 + rand.Float64()*0.2,
		ModelUsed:     "heuristic",
		MaxSession:    s.maxPerSession,
	}

	if remaining <= 0 {
		result.ProcessedText = ""
		result.Remaining = 0
		return result
	}

	s.sessions.Store(sessionID, remaining-1)
	result.Remaining = remaining - 1
	return result
}

func (s *AiService) GetRemaining(sessionID string) int {
	val, ok := s.sessions.Load(sessionID)
	if !ok {
		return s.maxPerSession
	}
	return val.(int)
}

// Simple heuristic text processing (no API key needed)
func processText(text string) string {
	// Normalize whitespace
	text = strings.Join(strings.Fields(text), " ")

	// Capitalize first letter
	if len(text) > 0 {
		r := []rune(text)
		r[0] = unicode.ToUpper(r[0])
		text = string(r)
	}

	// Ensure ends with period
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
	"infraestructuras":      {"acera", "asfalto", "calle", "farola", "puente", "semáforo", "alcantarillado", "iluminación"},
	"limpieza_urban":        {"basura", "limpi", "residuo", "recogida", "vertedero", "contenedor", "suci", "poda"},
	"seguridad":             {"policía", "seguridad", "delincuencia", "robo", "asalto", "vigilancia", "cámaras"},
	"transporte":            {"autobús", "bus", "transporte", "parada", "carril bici", "aparcamiento", "tráfico"},
	"educacion_cultura":     {"colegio", "escuela", "biblioteca", "educación", "cultural", "cultura", "taller"},
	"deporte_ocio":          {"deporte", "polideportivo", "parque", "jardín", "zona verde", "cancha", "piscina"},
	"salud_servicios_sociales": {"salud", "centro médico", "hospital", "ambulatorio", "sociales", "tercera edad", "discapacidad"},
	"comercio_empleo":       {"empleo", "comercio", "mercado", "trabajo", "paro", "emprend", "negocio"},
	"medio_ambiente":        {"reciclaje", "árbol", "plantar", "contaminación", "energía", "renovable", "sostenible"},
	"participacion":         {"votar", "participación", "consulta", "presupuesto participativo", "propuesta"},
}

func classifyCategory(text string) string {
	text = strings.ToLower(text)
	text = removeAccents(text)

	bestCat := "otros"
	bestScore := 0

	for cat, keywords := range categoryKeywords {
		score := 0
		for _, kw := range keywords {
			kw = removeAccents(strings.ToLower(kw))
			if strings.Contains(text, kw) {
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

var metadataKeywords = map[string][]string{
	"requires_location":   {"ubicación", "localización", "sitio", "lugar", "zona", "barrio", "zona de", "calle "},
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
