package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestClientIPFromHeader(t *testing.T) {
	tt := []struct {
		name string
		in   string
		out  string
	}{
		// Empty header.
		{name: "empty", in: "", out: ""},

		// Valid X-Real-IP header values.
		{name: "valid_ipv4", in: "100.100.100.100", out: "100.100.100.100"},
		{name: "valid_ipv4", in: "178.25.203.2", out: "178.25.203.2"},
		{name: "valid_ipv6_lower", in: "2345:0425:2ca1:0000:0000:0567:5673:23b5", out: "2345:425:2ca1::567:5673:23b5"},
		{name: "valid_ipv6_upper", in: "2345:0425:2CA1:0000:0000:0567:5673:23B5", out: "2345:425:2ca1::567:5673:23b5"},
		{name: "valid_ipv6_lower_short", in: "2345:425:2ca1::567:5673:23b5", out: "2345:425:2ca1::567:5673:23b5"},
		{name: "valid_ipv6_upper_short", in: "2345:425:2CA1::567:5673:23B5", out: "2345:425:2ca1::567:5673:23b5"},

		// Invalid X-Real-IP header values.
		{name: "invalid_ip", in: "invalid", out: ""},
		{name: "invalid_ip_with_port", in: "100.100.100.100:80", out: ""},
		{name: "invalid_multiple_ips", in: "100.100.100.100;100.100.100.101;100.100.100.102", out: ""},
		{name: "invalid_loopback", in: "127.0.0.1", out: ""},
		{name: "invalid_zeroes", in: "0.0.0.0", out: ""},
		{name: "invalid_loopback", in: "127.0.0.1", out: ""},
		{name: "invalid_private_ipv4_1", in: "192.168.0.1", out: ""},
		{name: "invalid_private_ipv4_2", in: "192.168.10.12", out: ""},
		{name: "invalid_private_ipv4_3", in: "172.16.0.0", out: ""},
		{name: "invalid_private_ipv4_4", in: "172.25.203.2", out: ""},
		{name: "invalid_private_ipv4_5", in: "10.0.0.0", out: ""},
		{name: "invalid_private_ipv4_6", in: "10.0.1.10", out: ""},
		{name: "invalid_private_ipv6_1", in: "fc00::1", out: ""},
		{name: "invalid_private_ipv6_2", in: "fc00:0425:2ca1:0000:0000:0567:5673:23b5", out: ""},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			req, _ := http.NewRequest("GET", "/", nil)
			req.Header.Add("X-Real-IP", tc.in)
			w := httptest.NewRecorder()

			r := chi.NewRouter()
			r.Use(ClientIPFromHeader("X-Real-IP"))

			var clientIP string
			r.Get("/", func(w http.ResponseWriter, r *http.Request) {
				clientIP = GetClientIP(r.Context())
				w.Write([]byte("Hello World"))
			})
			r.ServeHTTP(w, req)

			if w.Code != 200 {
				t.Errorf("Response Code should be 200")
			}

			if clientIP != tc.out {
				t.Errorf("expected %v, got %v", tc.out, clientIP)
			}
		})
	}
}

func TestClientIPFromXFFHeader(t *testing.T) {
	tt := []struct {
		name string
		xff  []string
		out  string
	}{
		{name: "empty", xff: []string{""}, out: ""},

		{name: "", xff: []string{"100.100.100.100"}, out: "100.100.100.100"},
		{name: "", xff: []string{"100.100.100.100, 200.200.200.200"}, out: "200.200.200.200"},
		{name: "", xff: []string{"100.100.100.100,200.200.200.200"}, out: "200.200.200.200"},
		{name: "", xff: []string{"100.100.100.100", "200.200.200.200"}, out: "200.200.200.200"},
		{name: "", xff: []string{"2001:db8:85a3:8d3:1319:8a2e:370:7348"}, out: "2001:db8:85a3:8d3:1319:8a2e:370:7348"},
		{name: "", xff: []string{"203.0.113.195, 2001:db8:85a3:8d3:1319:8a2e:370:7348"}, out: "2001:db8:85a3:8d3:1319:8a2e:370:7348"},
		{name: "", xff: []string{"5.5.5.5, 203.0.113.195, 2001:db8:85a3:8d3:1319:8a2e:370:7348", "7.7.7.7, 4.4.4.4"}, out: "4.4.4.4"},
	}

	r := chi.NewRouter()
	r.Use(ClientIPFromXFFHeader())

	for _, tc := range tt {
		req, _ := http.NewRequest("GET", "/", nil)
		for _, v := range tc.xff {
			req.Header.Add("X-Forwarded-For", v)
		}

		w := httptest.NewRecorder()

		clientIP := ""
		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			clientIP = GetClientIP(r.Context())
			w.Write([]byte("Hello World"))
		})
		r.ServeHTTP(w, req)

		if w.Code != 200 {
			t.Errorf("Response Code should be 200")
		}

		if clientIP != tc.out {
			t.Errorf("expected %v, got %v", tc.out, clientIP)
		}
	}
}

func TestClientIPFromRemoteAddr(t *testing.T) {
	req, _ := http.NewRequest("GET", "/", nil)
	req.RemoteAddr = "192.0.2.1:1234" // Simulate the remote address set by http.Server.

	w := httptest.NewRecorder()

	r := chi.NewRouter()
	r.Use(ClientIPFromRemoteAddr)

	var clientIP string
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		clientIP = GetClientIP(r.Context())
		w.Write([]byte("Hello World"))
	})
	r.ServeHTTP(w, req)

	if w.Code != 200 {
		t.Errorf("Response Code should be 200")
	}

	expected := "192.0.2.1"
	if clientIP != expected {
		t.Errorf("expected %v, got %v", expected, clientIP)
	}
}

// TestClientIPFromXFFHeaderWithTrustedPrefixes tests the trusted CIDR prefix
func TestClientIPFromXFFHeaderWithTrustedPrefixes(t *testing.T) {
	tt := []struct {
		name            string
		xff             []string
		trustedPrefixes []string
		expected        string
	}{
		// single trusted proxy, proxy ip should be skipped
		{
			name:            "single_trusted_proxy",
			xff:             []string{"8.8.8.8, 203.0.113.50"},
			trustedPrefixes: []string{"203.0.113.0/24"},
			expected:        "8.8.8.8",
		},
		// multiple trusted proxies chain
		{
			name:            "multiple_trusted_proxies",
			xff:             []string{"1.1.1.1, 203.0.113.10, 198.51.100.5"},
			trustedPrefixes: []string{"203.0.113.0/24", "198.51.100.0/24"},
			expected:        "1.1.1.1",
		},
		// all ipss in trusted range,should return empty (no untrusted client)
		{
			name:            "all_ips_trusted",
			xff:             []string{"203.0.113.10, 203.0.113.20"},
			trustedPrefixes: []string{"203.0.113.0/24"},
			expected:        "",
		},
		// ipv6 trusted range e.g. cloudflare
		{
			name:            "ipv6_trusted_range",
			xff:             []string{"2001:db8::1, 2606:4700::1"},
			trustedPrefixes: []string{"2606:4700::/32"},
			expected:        "2001:db8::1",
		},
		// mixed ip and ipv6 trusted ranges
		{
			name:            "mixed_ipv4_ipv6_trusted",
			xff:             []string{"8.8.8.8, 2606:4700::1, 203.0.113.5"},
			trustedPrefixes: []string{"2606:4700::/32", "203.0.113.0/24"},
			expected:        "8.8.8.8",
		},
		// trusted prefix with longer chain
		{
			name:            "long_proxy_chain",
			xff:             []string{"1.2.3.4, 5.6.7.8, 203.0.113.1, 198.51.100.1"},
			trustedPrefixes: []string{"203.0.113.0/24", "198.51.100.0/24"},
			expected:        "5.6.7.8",
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			req, _ := http.NewRequest("GET", "/", nil)
			for _, v := range tc.xff {
				req.Header.Add("X-Forwarded-For", v)
			}
			w := httptest.NewRecorder()

			r := chi.NewRouter()
			r.Use(ClientIPFromXFFHeader(tc.trustedPrefixes...))

			var clientIP string
			r.Get("/", func(w http.ResponseWriter, r *http.Request) {
				clientIP = GetClientIP(r.Context())
				w.Write([]byte("OK"))
			})
			r.ServeHTTP(w, req)

			if clientIP != tc.expected {
				t.Errorf("expected %q, got %q", tc.expected, clientIP)
			}
		})
	}
}

// TestXFFSpoofingPrevention tests ip spoofing attack scenarios in X-Forwarded-For context
func TestXFFSpoofingPrevention(t *testing.T) {
	tt := []struct {
		name            string
		xff             []string
		trustedPrefixes []string
		expected        string
		description     string
	}{
		{
			name:        "prepend_spoofed_loopback",
			xff:         []string{"127.0.0.1, 8.8.8.8"},
			expected:    "8.8.8.8",
			description: "Spoofed loopback ignored, real IP returned",
		},
		{
			name:        "prepend_spoofed_private",
			xff:         []string{"10.0.0.1, 8.8.8.8"},
			expected:    "8.8.8.8",
			description: "Spoofed private IP ignored, real IP returned",
		},
		// attacker prepends spoofed ip w trusted proxy in chain
		{
			name:            "spoof_with_trusted_proxy",
			xff:             []string{"127.0.0.1, 203.0.113.50, 198.51.100.1"},
			trustedPrefixes: []string{"198.51.100.0/24"},
			expected:        "203.0.113.50",
			description:     "Proxy skipped, spoofed loopback ignored, client IP returned",
		},
		// multiple xff headers,attacker injects first header
		{
			name:            "multi_header_injection_with_proxy",
			xff:             []string{"127.0.0.1", "8.8.8.8, 198.51.100.1"},
			trustedPrefixes: []string{"198.51.100.0/24"},
			expected:        "8.8.8.8",
			description:     "Attacker's header ignored, proxy chain processed correctly",
		},
		{
			name:        "multi_header_injection_loopback",
			xff:         []string{"127.0.0.1", "8.8.8.8"},
			expected:    "8.8.8.8",
			description: "Attacker injects loopback in separate header",
		},
		// rate limit bypass prevention,spoofed ipsshould be ignored
		{
			name:            "rate_limit_bypass_attempt",
			xff:             []string{"attacker.spoofed.ip, 8.8.8.8, 198.51.100.1"},
			trustedPrefixes: []string{"198.51.100.0/24"},
			expected:        "8.8.8.8",
			description:     "Invalid spoofed IP ignored, consistent client IP for rate limiting",
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			req, _ := http.NewRequest("GET", "/", nil)
			for _, v := range tc.xff {
				req.Header.Add("X-Forwarded-For", v)
			}
			w := httptest.NewRecorder()

			r := chi.NewRouter()
			r.Use(ClientIPFromXFFHeader(tc.trustedPrefixes...))

			var clientIP string
			r.Get("/", func(w http.ResponseWriter, r *http.Request) {
				clientIP = GetClientIP(r.Context())
				w.Write([]byte("OK"))
			})
			r.ServeHTTP(w, req)

			if clientIP != tc.expected {
				t.Errorf("%s: expected %q, got %q", tc.description, tc.expected, clientIP)
			}
		})
	}
}

// TestClientIPMiddlewareChaining verifies that the first middleware to set
func TestClientIPMiddlewareChaining(t *testing.T) {
	t.Run("header_before_xff", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/", nil)
		req.Header.Set("CF-Connecting-IP", "1.1.1.1")
		req.Header.Set("X-Forwarded-For", "2.2.2.2")
		w := httptest.NewRecorder()

		r := chi.NewRouter()
		r.Use(ClientIPFromHeader("CF-Connecting-IP"))
		r.Use(ClientIPFromXFFHeader())

		var clientIP string
		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			clientIP = GetClientIP(r.Context())
			w.Write([]byte("OK"))
		})
		r.ServeHTTP(w, req)

		expected := "1.1.1.1"
		if clientIP != expected {
			t.Errorf("expected %q (from header), got %q", expected, clientIP)
		}
	})

	t.Run("xff_before_remoteaddr", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/", nil)
		req.Header.Set("X-Forwarded-For", "8.8.8.8")
		req.RemoteAddr = "192.0.2.1:1234"
		w := httptest.NewRecorder()

		r := chi.NewRouter()
		r.Use(ClientIPFromXFFHeader())
		r.Use(ClientIPFromRemoteAddr)

		var clientIP string
		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			clientIP = GetClientIP(r.Context())
			w.Write([]byte("OK"))
		})
		r.ServeHTTP(w, req)

		expected := "8.8.8.8"
		if clientIP != expected {
			t.Errorf("expected %q (from XFF), got %q", expected, clientIP)
		}
	})

	t.Run("empty_header_falls_through", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/", nil)
		req.Header.Set("X-Forwarded-For", "8.8.8.8")
		w := httptest.NewRecorder()

		r := chi.NewRouter()
		r.Use(ClientIPFromHeader("CF-Connecting-IP"))
		r.Use(ClientIPFromXFFHeader())

		var clientIP string
		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			clientIP = GetClientIP(r.Context())
			w.Write([]byte("OK"))
		})
		r.ServeHTTP(w, req)

		expected := "8.8.8.8"
		if clientIP != expected {
			t.Errorf("expected %q (from XFF fallback), got %q", expected, clientIP)
		}
	})

	t.Run("private_header_falls_through", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/", nil)
		req.Header.Set("X-Real-IP", "192.168.1.1") // private ignoredd
		req.Header.Set("X-Forwarded-For", "8.8.8.8")
		w := httptest.NewRecorder()

		r := chi.NewRouter()
		r.Use(ClientIPFromHeader("X-Real-IP"))
		r.Use(ClientIPFromXFFHeader())

		var clientIP string
		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			clientIP = GetClientIP(r.Context())
			w.Write([]byte("OK"))
		})
		r.ServeHTTP(w, req)

		expected := "8.8.8.8"
		if clientIP != expected {
			t.Errorf("expected %q (XFF after private rejected), got %q", expected, clientIP)
		}
	})
}

// TestPrivateIPWithTrustedPrefixes Should IsPrivate()/IsLoopback() checks be dropped when trusted prefixes are configured based  adam-p blog
func TestPrivateIPWithTrustedPrefixes(t *testing.T) {
	tt := []struct {
		name            string
		xff             string
		trustedPrefixes []string
		currentResult   string
		proposedResult  string
		description     string
	}{
		// k8s pod to pod: both ip are private
		{
			name:            "k8s_pod_to_pod",
			xff:             "10.244.1.50, 10.244.0.10",
			trustedPrefixes: []string{"10.244.0.0/24"},
			currentResult:   "",            // both private both skipped
			proposedResult:  "10.244.1.50", // only trusted prefix filters
			description:     "Pod client through service mesh sidecar",
		},
		// nginx ingress with private proxy ip
		{
			name:            "nginx_private_proxy",
			xff:             "203.0.113.50, 192.168.1.10",
			trustedPrefixes: []string{"192.168.1.0/24"},
			currentResult:   "203.0.113.50", // woks public client
			proposedResult:  "203.0.113.50", // dame
			description:     "Public client through private nginx",
		},
		// aws internal load balancer
		{
			name:            "aws_internal_lb",
			xff:             "8.8.8.8, 10.0.0.50",
			trustedPrefixes: []string{"10.0.0.0/16"},
			currentResult:   "8.8.8.8", // works LB skipped via trusted prefix
			proposedResult:  "8.8.8.8", // same
			description:     "Public client through internal LB",
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			req, _ := http.NewRequest("GET", "/", nil)
			req.Header.Set("X-Forwarded-For", tc.xff)
			w := httptest.NewRecorder()

			r := chi.NewRouter()
			r.Use(ClientIPFromXFFHeader(tc.trustedPrefixes...))

			var clientIP string
			r.Get("/", func(w http.ResponseWriter, r *http.Request) {
				clientIP = GetClientIP(r.Context())
				w.Write([]byte("OK"))
			})
			r.ServeHTTP(w, req)

			t.Logf("Scenario: %s", tc.description)
			t.Logf("XFF: %s, Trusted: %v", tc.xff, tc.trustedPrefixes)
			t.Logf("Result: %q (current expected: %q, proposed: %q)",
				clientIP, tc.currentResult, tc.proposedResult)

			if clientIP != tc.currentResult && clientIP != tc.proposedResult {
				t.Errorf("unexpected: got %q", clientIP)
			}
			if clientIP == tc.proposedResult && tc.proposedResult != tc.currentResult {
				t.Logf("now matches")
			}
		})
	}
}
