package main

import "testing"

func TestCounterRace(t *testing.T) {
	sc := NewSessionCounter(5)
	done := make(chan bool)
	for i := 0; i < 50; i++ {
		go func() {
			for j := 0; j < 200; j++ {
				if sc.Acquire("1.2.3.4:1234") {
					sc.Release("1.2.3.4:1234")
				}
			}
			done <- true
		}()
	}
	for i := 0; i < 50; i++ {
		<-done
	}
	if got := len(sc.counts); got != 0 {
		t.Fatalf("counter leaked entries: %d", got)
	}
}

func TestHostOf(t *testing.T) {
	cases := map[string]string{
		"1.2.3.4:1234":     "1.2.3.4",
		"[::1]:2222":       "::1",
		"[2405:201::1]:22": "2405:201::1",
		"no-port":          "no-port",
	}
	for in, want := range cases {
		if got := hostOf(in); got != want {
			t.Errorf("hostOf(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestLoopbackExemptFromCap(t *testing.T) {
	sc := NewSessionCounter(5)

	// ttyd / tunnel bridge: every session arrives from loopback, must not be capped
	for i := 0; i < 50; i++ {
		if !sc.Acquire("127.0.0.1:5000") {
			t.Fatalf("loopback session %d was capped", i)
		}
	}
	if !sc.Acquire("[::1]:5000") {
		t.Fatal("IPv6 loopback was capped")
	}

	// real remote IPs are still capped at maxPerIP
	for i := 0; i < 5; i++ {
		if !sc.Acquire("203.0.113.7:2222") {
			t.Fatalf("remote session %d rejected early", i)
		}
	}
	if sc.Acquire("203.0.113.7:2222") {
		t.Fatal("remote IP exceeded cap but was allowed")
	}
}
