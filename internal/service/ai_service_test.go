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
	}

	for _, tc := range tests {
		got := processText(tc.input)
		if got != tc.expected {
			t.Errorf("processText(%q) = %q; want %q", tc.input, got, tc.expected)
		}
	}
}

func TestClassifyCategory(t *testing.T) {
	cats := []struct {
		text string
		cat  string
	}{
		{"necesitamos más farolas en la calle", "infraestructuras"},
		{"patrulla la policia", "seguridad"},
		{"recogida de basuras deficiente", "limpieza_urban"},
		{"cosas random sin sentido claro", "otros"},
	}

	for _, tc := range cats {
		got := classifyCategory(tc.text)
		if got != tc.cat {
			t.Errorf("classifyCategory(%q) = %q; want %q", tc.text, got, tc.cat)
		}
	}
}

func TestExtractMetadata(t *testing.T) {
	tags := extractMetadata("Es urgente y peligroso para los vecinos")
	if len(tags) == 0 {
		t.Error("expected metadata tags, got none")
	}
}

func TestImproveText(t *testing.T) {
	svc := NewAiService(10)
	result := svc.Improve("poner bancos en el parque", "session1")
	if result.ProcessedText == "" {
		t.Error("expected processed text")
	}
	if result.Remaining != 9 {
		t.Errorf("expected 9 remaining, got %d", result.Remaining)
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
