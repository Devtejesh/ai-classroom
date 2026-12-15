package services

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestCareerV6BankParagraph(t *testing.T) {
	source := "Circular No 07 dated 01.04.2026. Last date for submission of signed original/self-attested hard copies / Soft Copies of application along with supporting documents if any on or before 12:00 PM 08.05.2026 (Friday)."
	fields := careerV6Rules(source)
	if fields["application_end"].Value != "2026-05-08" {
		t.Fatalf("unexpected fields: %+v", fields)
	}
	if fields["posted_at"].Value != "" {
		t.Fatal("ambiguous circular date should not be inferred")
	}
}
func TestCareerV6DateEvidence(t *testing.T) {
	source := "Application deadline: 11 Jan 2027. Interview date: 20 Jan 2027. Qualifications: Bachelor's degree."
	if !careerV6Validate(source, "application_end", careerV6Evidence{"2027-01-11", "Application deadline: 11 Jan 2027"}) {
		t.Fatal("valid deadline rejected")
	}
	for _, f := range []careerV6Evidence{{"2027-01-20", "Interview date: 20 Jan 2027"}, {"2027-01-12", "Application deadline: 11 Jan 2027"}, {"2027-01-11", "Application deadline: 11 January 2027"}} {
		if careerV6Validate(source, "application_end", f) {
			t.Fatalf("accepted invalid evidence: %+v", f)
		}
	}
	if careerV6Validate(source, "qualification", careerV6Evidence{"Master's degree", "Qualifications: Bachelor's degree"}) {
		t.Fatal("invented qualification accepted")
	}
	if !careerV6Validate(source, "qualification", careerV6Evidence{"Bachelor's degree", "Qualifications: Bachelor's degree"}) {
		t.Fatal("valid qualification rejected")
	}
}
func TestCareerV6NoFalseDeadline(t *testing.T) {
	for _, source := range []string{"Interview date: 20 Dec 2026", "Last date for payment of fee on or before 20 Dec 2026", "Application deadline: 31 Feb 2027"} {
		if careerV6Rules(source)["application_end"].Value != "" {
			t.Fatalf("false deadline: %s", source)
		}
	}
}
func TestCareerV6PreserveExisting(t *testing.T) {
	d := CareerDetailsV5{End: "2027-01-31"}
	careerV6ApplyRules("Application deadline: 11 Jan 2027", &d)
	if d.End != "2027-01-31" {
		t.Fatal("overwrote verified field")
	}
}
func TestCareerV6Limits(t *testing.T) {
	s := strings.Repeat("text ", 5000)
	if len(careerV6Source(s)) > 12000 || len(careerV6PromptSource(s)) > 3200 {
		t.Fatal("source budget exceeded")
	}
	t.Setenv("CAREER_AI_DAILY_LIMIT", "200")
	if careerV6LimitEnv() != 20 {
		t.Fatal("daily cap exceeded")
	}
}

func TestCareerV6ConflictingDates(t *testing.T) {
	source := "Application deadline: 11 Jan 2027. Application deadline: 15 Jan 2027."
	if careerV6Rules(source)["application_end"].Value != "" {
		t.Fatal("conflicting deadlines must not be inferred")
	}
}

func TestCareerV6MailingAddress(t *testing.T) {
	source := "Postal address: Guntur, Andhra Pradesh."
	if careerV6Validate(source, "location", careerV6Evidence{"Guntur, Andhra Pradesh", source}) {
		t.Fatal("mailing address must not be treated as job location")
	}
}

type careerV6MockTransport func(*http.Request) (*http.Response, error)

func (f careerV6MockTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestCareerV6ProviderMocks(t *testing.T) {
	evidence := `{"application_end":{"value":"2027-01-11","evidence":"Application deadline: 11 Jan 2027"}}`
	for _, name := range []string{"groq", "gemini"} {
		t.Run(name, func(t *testing.T) {
			var payload map[string]any
			client := &http.Client{Transport: careerV6MockTransport(func(r *http.Request) (*http.Response, error) {
				if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
					t.Fatal(err)
				}
				if r.Method != "POST" {
					t.Fatal("wrong method")
				}
				var response any
				if name == "groq" {
					if r.URL.Host != "api.groq.com" || r.Header.Get("Authorization") != "Bearer test-key" || payload["max_completion_tokens"] != float64(600) {
						t.Fatal("invalid Groq request")
					}
					response = map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": evidence}}}, "usage": map[string]int{"prompt_tokens": 100, "completion_tokens": 30, "total_tokens": 130}}
				} else {
					if r.URL.Host != "generativelanguage.googleapis.com" || r.Header.Get("x-goog-api-key") != "test-key" {
						t.Fatal("invalid Gemini request")
					}
					cfg, _ := payload["generationConfig"].(map[string]any)
					if cfg["maxOutputTokens"] != float64(600) {
						t.Fatal("invalid Gemini output limit")
					}
					response = map[string]any{"candidates": []any{map[string]any{"content": map[string]any{"parts": []any{map[string]string{"text": evidence}}}}}, "usageMetadata": map[string]int{"promptTokenCount": 100, "candidatesTokenCount": 30, "totalTokenCount": 130}}
				}
				raw, _ := json.Marshal(response)
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(raw))), Header: make(http.Header)}, nil
			})}
			item := careerV6Item{Source: "Application deadline: 11 Jan 2027", Title: "Mock job"}
			fields, usage, err := careerV6Call(context.Background(), client, careerV6Provider{Name: name, Key: "test-key", Model: "test-model"}, item, []string{"application_end"})
			if err != nil || fields["application_end"].Value != "2027-01-11" || usage.Total != 130 {
				t.Fatalf("provider validation failed: fields=%v usage=%v error=%v", fields, usage, err)
			}
		})
	}
}
