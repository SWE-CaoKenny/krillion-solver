package game

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Exercise request construction and real JSON decoding without opening sockets.
// This also lets the tests run in environments that prohibit local listeners.
type handlerTransport struct{ handler http.Handler }

func (h handlerTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	if err := r.Context().Err(); err != nil {
		return nil, err
	}
	w := httptest.NewRecorder()
	h.handler.ServeHTTP(w, r)
	return w.Result(), nil
}

func testClient(handler http.HandlerFunc) *Client {
	return &Client{BaseURL: "https://krillion.test", HTTP: &http.Client{Transport: handlerTransport{handler}}}
}

func fixture() (today, popularity) {
	r := Demo()
	d := today{Date: r.Date, DayNumber: r.DayNumber, ResetsAt: json.RawMessage(`"2026-10-22T04:00:00Z"`)}
	v := popularity{Date: r.Date, AsOf: "2026-10-21T12:00:00Z", Prompts: map[string]map[string]int{}}
	for _, p := range r.Prompts {
		d.Prompts = append(d.Prompts, prompt{ID: p.ID, Text: p.Text})
		counts := map[string]int{}
		for _, a := range p.Options {
			counts[a.Answer] = a.Players
		}
		v.Prompts[p.ID] = counts
	}
	return d, v
}

func serve(t *testing.T, d today, v popularity) (*Client, *int) {
	requests := 0
	return testClient(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.Method != "GET" || r.Header.Get("Cookie") != "" || r.Header.Get("Authorization") != "" || r.ContentLength > 0 {
			t.Errorf("request needs to be an anonymous GET: %v", r)
		}
		switch r.URL.Path {
		case "/api/today":
			json.NewEncoder(w).Encode(d)
		case "/api/answer-popularity":
			if r.URL.Query().Get("date") != d.Date {
				t.Errorf("wrong date: %s", r.URL.RawQuery)
			}
			json.NewEncoder(w).Encode(v)
		default:
			t.Errorf("unexpected request: %s", r.URL)
		}
	}), &requests
}

func TestSolveRanksRarestFirst(t *testing.T) {
	d, v := fixture()
	v.Prompts["p1"]["Zero"] = 0
	v.Prompts["p1"]["  "] = 4
	c, requests := serve(t, d, v)
	got, err := c.Solve(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	p := got.Prompts[0]
	if *requests != 2 || len(got.Prompts) != 7 || got.ResetsAt == nil || got.AsOf == nil || got.Demo {
		t.Fatalf("unexpected result: %+v; requests=%d", got, *requests)
	}
	if len(p.Options) != 3 || p.Options[0].Answer != "Dekalog" || p.Options[2].Answer != "Breaking Bad" || p.Players != 2613 {
		t.Fatalf("options not ranked rarest first or empty entries kept: %+v", p)
	}
	if !strings.Contains(got.Plain(), "Dekalog") {
		t.Fatal("plain output omitted an option")
	}
}

func TestSolveAllowsRoundWithNoAnswersYet(t *testing.T) {
	d, v := fixture()
	delete(v.Prompts, "p7")
	c, _ := serve(t, d, v)
	got, err := c.Solve(context.Background())
	if err != nil || len(got.Prompts[6].Options) != 0 {
		t.Fatalf("empty round should load: %v %+v", err, got.Prompts[6])
	}
}

func TestSolveRejectsIncompleteData(t *testing.T) {
	for _, test := range []struct {
		name   string
		mutate func(*today, *popularity)
	}{
		{"duplicate today ID", func(d *today, v *popularity) { d.Prompts[1].ID = d.Prompts[0].ID }},
		{"empty prompt text", func(d *today, v *popularity) { d.Prompts[1].Text = " " }},
		{"invalid date", func(d *today, v *popularity) { d.Date = "not-a-date" }},
		{"missing round", func(d *today, v *popularity) { d.Prompts = d.Prompts[:6] }},
	} {
		t.Run(test.name, func(t *testing.T) {
			d, v := fixture()
			test.mutate(&d, &v)
			c, _ := serve(t, d, v)
			if _, err := c.Solve(context.Background()); err == nil {
				t.Fatal("expected incomplete data to fail")
			}
		})
	}
}

func TestDateMismatchRetriesOnce(t *testing.T) {
	d, v := fixture()
	calls := 0
	c := testClient(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.URL.Path == "/api/today" {
			json.NewEncoder(w).Encode(d)
		} else {
			v.Date = "2026-10-20"
			json.NewEncoder(w).Encode(v)
		}
	})
	_, err := c.Solve(context.Background())
	if err == nil || calls != 4 {
		t.Fatalf("expected bounded retry, calls=%d err=%v", calls, err)
	}
}

func TestHTTPErrors(t *testing.T) {
	for _, status := range []int{403, 429, 500, 200} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			calls := 0
			c := testClient(func(w http.ResponseWriter, r *http.Request) {
				calls++
				w.WriteHeader(status)
				fmt.Fprint(w, "<html>not JSON</html>")
			})
			_, err := c.Solve(context.Background())
			if err == nil || calls != 1 {
				t.Fatalf("expected one failed request, calls=%d err=%v", calls, err)
			}
		})
	}
}

func TestCancelledRequest(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := NewClient().Solve(ctx)
	if err == nil || !strings.Contains(err.Error(), "canceled") {
		t.Fatalf("unexpected cancellation: %v", err)
	}
}

func TestSafeOutput(t *testing.T) {
	if got := SafeText("name\x1b\n\a"); got != "name " {
		t.Fatalf("unsafe text: %q", got)
	}
	if !strings.Contains(Demo().Plain(), "DEMO") {
		t.Fatal("demo must be labeled")
	}
}
