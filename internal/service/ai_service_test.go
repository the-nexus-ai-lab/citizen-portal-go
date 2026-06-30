package service

import "testing"

func TestProcessText(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"hola mundo", "Hola mundo."},
		{"  espacios   multiples  ", "Espacios multiples."},
		{"Ya termina.", "Ya termina."},
		{"¡Hola!", "¡Hola!"},
		{"Pregunta?", "Pregunta?"},
	}

	for _, tc := range tests {
		got := processText(tc.input)
		if got != tc.expected {
			t.Errorf("processText(%q) = %q; want %q", tc.input, got, tc.expected)
		}
	}
}

func TestClassifyCategory(t *testing.T) {
	tests := []struct {
		text string
		cat  string
	}{
		{"necesitamos más farolas en la calle", "infraestructuras"},
		{"patrulla la policia", "seguridad"},
		{"recogida de basuras deficiente", "limpieza_urban"},
		{"cosas random sin sentido claro", "otros"},
		{"colegio necesita reparaciones", "educacion_cultura"},
		{"plantar arboles en el parque", "medio_ambiente"},
		{"presupuesto participativo para el barrio", "participacion"},
		{"autobuses no pasan suficientes", "transporte"},
	}

	for _, tc := range tests {
		got := classifyCategory(tc.text)
		if got != tc.cat {
			t.Errorf("classifyCategory(%q) = %q; want %q", tc.text, got, tc.cat)
		}
	}
}

func TestClassifySubcategory(t *testing.T) {
	tests := []struct {
		text     string
		category string
		sub      string
	}{
		{"farolas rotas en la calle", "infraestructuras", "alumbrado"},
		{"acera en mal estado", "infraestructuras", "aceras"},
		{"contenedores de basura llenos", "limpieza_urban", "recogida_residuos"},
		{"policia no patrulla suficiente", "seguridad", "seguridad_ciudadana"},
		{"carril bici", "transporte", "movilidad_sostenible"},
	}

	for _, tc := range tests {
		got := classifySubcategory(tc.text, tc.category)
		if got != tc.sub {
			t.Errorf("classifySubcategory(%q, %q) = %q; want %q", tc.text, tc.category, got, tc.sub)
		}
	}
}

func TestExtractMetadata(t *testing.T) {
	tags := extractMetadata("Es urgente y peligroso para los vecinos")
	if len(tags) == 0 {
		t.Error("expected metadata tags, got none")
	}

	hasUrgent := false
	hasSafety := false
	for _, tag := range tags {
		if tag == "urgent" {
			hasUrgent = true
		}
		if tag == "safety_concern" {
			hasSafety = true
		}
	}
	if !hasUrgent {
		t.Error("expected 'urgent' metadata tag")
	}
	if !hasSafety {
		t.Error("expected 'safety_concern' metadata tag")
	}
}

func TestExtractMetadataLocation(t *testing.T) {
	tags := extractMetadata("en la zona del barrio San Juan necesitamos inversión")
	hasLocation := false
	hasBudget := false
	for _, tag := range tags {
		if tag == "requires_location" {
			hasLocation = true
		}
		if tag == "requires_budget" {
			hasBudget = true
		}
	}
	if !hasLocation {
		t.Error("expected 'requires_location' metadata tag")
	}
	if !hasBudget {
		t.Error("expected 'requires_budget' metadata tag")
	}
}

func TestImproveText(t *testing.T) {
	svc := NewAiService(10)
	result := svc.Improve("poner bancos en el parque", "session1")
	if result.ProcessedText == "" {
		t.Error("expected processed text")
	}
	if result.Subcategory == "" {
		t.Error("expected subcategory")
	}
	if result.Remaining != 9 {
		t.Errorf("expected 9 remaining, got %d", result.Remaining)
	}
	if result.Confidence <= 0 {
		t.Error("expected confidence > 0")
	}
}

func TestImproveRateLimit(t *testing.T) {
	svc := NewAiService(3)

	for i := 0; i < 3; i++ {
		r := svc.Improve("test", "ratelimit")
		if r.ProcessedText == "" {
			t.Errorf("expected processed text on attempt %d", i+1)
		}
	}

	r := svc.Improve("test", "ratelimit")
	if r.ProcessedText != "" {
		t.Error("expected empty text when rate limited")
	}
	if r.Remaining != 0 {
		t.Errorf("expected 0 remaining, got %d", r.Remaining)
	}
}

func TestImproveDifferentSessions(t *testing.T) {
	svc := NewAiService(5)

	r1 := svc.Improve("test", "session_a")
	r2 := svc.Improve("test", "session_b")

	if r1.Remaining != 4 {
		t.Errorf("session_a: expected 4, got %d", r1.Remaining)
	}
	if r2.Remaining != 4 {
		t.Errorf("session_b: expected 4, got %d", r2.Remaining)
	}
}

func TestParseAIJSON(t *testing.T) {
	content := `{"processedText":"Mejorar las aceras del centro.","category":"infraestructuras","subcategory":"aceras","metadata":["requires_location","requires_budget"],"confidence":0.92}`
	result := parseAIJSON(content, "", "test-model")
	if result == nil {
		t.Fatal("expected parsed result")
	}
	if result.ProcessedText != "Mejorar las aceras del centro." {
		t.Errorf("expected 'Mejorar las aceras del centro.', got %q", result.ProcessedText)
	}
	if result.Category != "infraestructuras" {
		t.Errorf("expected 'infraestructuras', got %q", result.Category)
	}
	if result.Subcategory != "aceras" {
		t.Errorf("expected 'aceras', got %q", result.Subcategory)
	}
	if len(result.Metadata) != 2 {
		t.Errorf("expected 2 metadata tags, got %d", len(result.Metadata))
	}
	if result.Confidence != 0.92 {
		t.Errorf("expected 0.92, got %f", result.Confidence)
	}
	if result.ModelUsed != "test-model" {
		t.Errorf("expected 'test-model', got %q", result.ModelUsed)
	}
}

func TestParseAIJSONWithCodeBlock(t *testing.T) {
	content := "```json\n{\"processedText\":\"Test text\",\"category\":\"medio_ambiente\",\"subcategory\":\"\",\"metadata\":[\"environmental\"],\"confidence\":0.88}\n```"
	result := parseAIJSON(content, "", "test")
	if result == nil {
		t.Fatal("expected parsed result from code block")
	}
	if result.Category != "medio_ambiente" {
		t.Errorf("expected 'medio_ambiente', got %q", result.Category)
	}
}

func TestParseAIJSONInvalidCategory(t *testing.T) {
	content := `{"processedText":"Test text","category":"invalid_cat","subcategory":"","metadata":[],"confidence":0.9}`
	result := parseAIJSON(content, "", "test")
	if result == nil {
		t.Fatal("expected parsed result")
	}
	if result.Category != "otros" {
		t.Errorf("invalid category should default to 'otros', got %q", result.Category)
	}
}

func TestGetRemaining(t *testing.T) {
	svc := NewAiService(8)
	r := svc.GetRemaining("new_session")
	if r != 8 {
		t.Errorf("expected 8, got %d", r)
	}

	svc.Improve("test", "new_session")
	r = svc.GetRemaining("new_session")
	if r != 7 {
		t.Errorf("expected 7, got %d", r)
	}
}

func TestEmptyInput(t *testing.T) {
	svc := NewAiService(10)
	result := svc.Improve("", "empty")
	if result.ProcessedText != "" {
		t.Errorf("expected empty processed text for empty input, got %q", result.ProcessedText)
	}
	if result.Category != "otros" {
		t.Errorf("expected 'otros' category for empty input, got %q", result.Category)
	}
}
