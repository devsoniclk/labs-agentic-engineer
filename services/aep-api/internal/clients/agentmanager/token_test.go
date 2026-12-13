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

package agentmanager

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// The cache decides whether to reuse a token with time.Now().Before(cachedUntil). Before uses the
// monotonic clock reading when both sides carry one, and that reading does not advance while the
// host is suspended, so a cached expiry that keeps it outlives the token by the length of the sleep.
func TestTokenCachesWallClockExpiry(t *testing.T) {
	idp := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"tok","expires_in":3600}`))
	}))
	defer idp.Close()

	c := New(Config{TokenURL: idp.URL, ClientID: "id", ClientSecret: "secret"})
	if _, err := c.(*client).token(context.Background(), scopeAgent); err != nil {
		t.Fatal(err)
	}
	until := c.(*client).cachedUntil
	if until != until.Round(0) {
		t.Fatalf("cached expiry keeps a monotonic clock reading: %v", until)
	}
}
