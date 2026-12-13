// Copyright (c) 2026, WSO2 LLC. (https://www.wso2.com).
//
// WSO2 LLC. licenses this file to you under the Apache License,
// Version 2.0 (the "License"); you may not use this file except
// in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing,
// software distributed under the License is distributed on an
// "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
// KIND, either express or implied.  See the License for the
// specific language governing permissions and limitations
// under the License.

package oauth

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"
)

// tokenServer is a client_credentials endpoint that answers token-<n> and
// counts the requests it served.
func tokenServer(expiresIn int) (*httptest.Server, func() int) {
	var mu sync.Mutex
	requests := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests++
		n := requests
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"token-` + strconv.Itoa(n) + `","expires_in":` +
			strconv.Itoa(expiresIn) + `}`))
	}))
	return srv, func() int {
		mu.Lock()
		defer mu.Unlock()
		return requests
	}
}

func TestTokenProvider_CachesUntilExpiry(t *testing.T) {
	srv, requests := tokenServer(3600)
	defer srv.Close()
	p := NewTokenProvider(srv.URL, "id", "secret", "")

	for range 2 {
		tok, err := p.Token()
		if err != nil {
			t.Fatal(err)
		}
		if tok != "token-1" {
			t.Fatalf("token = %q, want token-1", tok)
		}
	}
	if requests() != 1 {
		t.Fatalf("token requests = %d, want 1 (cached)", requests())
	}
}

func TestTokenProvider_RefetchesAnExpiredToken(t *testing.T) {
	srv, requests := tokenServer(3600)
	defer srv.Close()
	p := NewTokenProvider(srv.URL, "id", "secret", "")

	if _, err := p.Token(); err != nil {
		t.Fatal(err)
	}
	p.expiresAt = time.Now().Add(-time.Second)
	if tok, err := p.Token(); err != nil || tok != "token-2" {
		t.Fatalf("token = %q, err = %v, want a fresh token", tok, err)
	}
	if requests() != 2 {
		t.Fatalf("token requests = %d, want 2", requests())
	}
}

// The cached expiry is compared against the wall clock: a monotonic reading
// in it freezes while the host is suspended, so a token that expired during
// the suspend is still served.
func TestTokenProvider_CachesWallClockExpiry(t *testing.T) {
	srv, _ := tokenServer(3600)
	defer srv.Close()
	p := NewTokenProvider(srv.URL, "id", "secret", "")

	if _, err := p.Token(); err != nil {
		t.Fatal(err)
	}
	if expiresAt := p.expiresAt; expiresAt != expiresAt.Round(0) {
		t.Fatalf("cached expiry keeps a monotonic clock reading: %v", expiresAt)
	}
}
