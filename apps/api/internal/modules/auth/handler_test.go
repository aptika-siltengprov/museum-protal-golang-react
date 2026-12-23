package auth_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alexedwards/scs/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"museum-portal/api/internal/gen/openapi"
	"museum-portal/api/internal/modules/auth"
	platformauth "museum-portal/api/internal/platform/auth"
	"museum-portal/api/internal/platform/httpserver"
)

type stubStaffReader struct {
	byEmail map[string]auth.StaffRecord
}

func (s stubStaffReader) GetByEmail(_ context.Context, email string) (auth.StaffRecord, error) {
	rec, ok := s.byEmail[email]
	if !ok {
		return auth.StaffRecord{}, auth.ErrNotFound
	}
	return rec, nil
}

type testStrictServer struct {
	*auth.Handler
}

func (testStrictServer) GetHealth(context.Context, openapi.GetHealthRequestObject) (openapi.GetHealthResponseObject, error) {
	return openapi.GetHealth200JSONResponse{}, nil
}

func newTestRouter(t *testing.T, records ...auth.StaffRecord) (http.Handler, *scs.SessionManager) {
	t.Helper()
	byEmail := make(map[string]auth.StaffRecord, len(records))
	for _, r := range records {
		byEmail[r.Email] = r
	}

	sm := scs.New()
	sm.Cookie.Name = "museum_session"
	sm.Cookie.HttpOnly = true
	sm.Cookie.SameSite = http.SameSiteLaxMode
	sm.Cookie.Path = "/"

	verifier := platformauth.NewArgon2idHasher()
	svc := auth.NewService(stubStaffReader{byEmail: byEmail}, verifier)
	handler := auth.NewHandler(svc, sm)

	router := httpserver.NewRouter(httpserver.Options{
		SessionManager: sm,
		StrictServer:   &testStrictServer{Handler: handler},
	})
	return router, sm
}

func postLogin(router http.Handler, body map[string]any, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	payload, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestPostAuthLogin_Success(t *testing.T) {
	hasher := platformauth.NewArgon2idHasher()
	hash, err := hasher.Hash("SecretPass123!")
	require.NoError(t, err)

	router, _ := newTestRouter(t, auth.StaffRecord{
		ID:           "11111111-1111-1111-1111-111111111111",
		Email:        "curator@museum.org",
		DisplayName:  "Ada Lovelace",
		PasswordHash: &hash,
		IsActive:     true,
		Roles:        []string{"curator"},
	})

	rec := postLogin(router, map[string]any{
		"email":    "  CURATOR@museum.org  ",
		"password": "SecretPass123!",
	})

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Header().Get("Content-Type"), "application/json")

	var body openapi.StaffMember
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "11111111-1111-1111-1111-111111111111", body.Id.String())
	assert.Equal(t, openapi.StaffMember{
		Id:          body.Id,
		Email:       "curator@museum.org",
		DisplayName: "Ada Lovelace",
		Roles:       []string{"curator"},
	}, body)

	cookies := rec.Result().Cookies()
	require.NotEmpty(t, cookies)
	sessionCookie := cookies[0]
	assert.Equal(t, "museum_session", sessionCookie.Name)
	assert.True(t, sessionCookie.HttpOnly)
	assert.Equal(t, http.SameSiteLaxMode, sessionCookie.SameSite)
}

func TestPostAuthLogin_RenewsSessionToken(t *testing.T) {
	hasher := platformauth.NewArgon2idHasher()
	hash, err := hasher.Hash("SecretPass123!")
	require.NoError(t, err)

	router, sm := newTestRouter(t, auth.StaffRecord{
		ID:           "11111111-1111-1111-1111-111111111111",
		Email:        "curator@museum.org",
		DisplayName:  "Ada Lovelace",
		PasswordHash: &hash,
		IsActive:     true,
		Roles:        []string{"curator"},
	})

	// Seed a pre-existing session cookie before login.
	seedHandler := sm.LoadAndSave(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sm.Put(r.Context(), "preexisting", "value")
		w.WriteHeader(http.StatusOK)
	}))
	seedRec := httptest.NewRecorder()
	seedHandler.ServeHTTP(seedRec, httptest.NewRequest(http.MethodGet, "/", nil))
	require.NotEmpty(t, seedRec.Result().Cookies())
	oldCookie := seedRec.Result().Cookies()[0]

	rec := postLogin(router, map[string]any{
		"email":    "curator@museum.org",
		"password": "SecretPass123!",
	}, oldCookie)

	require.Equal(t, http.StatusOK, rec.Code)
	require.NotEmpty(t, rec.Result().Cookies())
	newCookie := rec.Result().Cookies()[0]
	assert.NotEqual(t, oldCookie.Value, newCookie.Value)
}

func TestPostAuthLogin_InvalidCredentialsIdentical401(t *testing.T) {
	hasher := platformauth.NewArgon2idHasher()
	hash, err := hasher.Hash("SecretPass123!")
	require.NoError(t, err)

	router, _ := newTestRouter(t,
		auth.StaffRecord{
			ID:           "11111111-1111-1111-1111-111111111111",
			Email:        "active@museum.org",
			DisplayName:  "Active Staff",
			PasswordHash: &hash,
			IsActive:     true,
			Roles:        []string{"editor"},
		},
		auth.StaffRecord{
			ID:           "22222222-2222-2222-2222-222222222222",
			Email:        "inactive@museum.org",
			DisplayName:  "Inactive Staff",
			PasswordHash: &hash,
			IsActive:     false,
			Roles:        []string{"editor"},
		},
	)

	cases := []struct {
		name     string
		email    string
		password string
	}{
		{name: "unknown email", email: "nobody@museum.org", password: "SecretPass123!"},
		{name: "wrong password", email: "active@museum.org", password: "wrong"},
		{name: "inactive staff member", email: "inactive@museum.org", password: "SecretPass123!"},
	}

	var firstProblem openapi.ProblemDetails
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := postLogin(router, map[string]any{
				"email":    tc.email,
				"password": tc.password,
			})
			require.Equal(t, http.StatusUnauthorized, rec.Code)
			assert.Contains(t, rec.Header().Get("Content-Type"), httpserver.ProblemJSONContentType)

			var problem openapi.ProblemDetails
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &problem))
			assert.Equal(t, int32(401), problem.Status)
			require.NotNil(t, problem.Detail)
			assert.Equal(t, "Invalid email or password.", *problem.Detail)

			if i == 0 {
				firstProblem = problem
			} else {
				assert.Equal(t, firstProblem, problem)
			}
		})
	}
}

func TestPostAuthLogin_ValidationError422(t *testing.T) {
	router, _ := newTestRouter(t)

	for _, tc := range []struct {
		name string
		body map[string]any
	}{
		{name: "empty email", body: map[string]any{"email": "   ", "password": "secret"}},
		{name: "malformed email", body: map[string]any{"email": "not-an-email", "password": "secret"}},
		{name: "display name email", body: map[string]any{"email": "Alice <alice@museum.org>", "password": "secret"}},
		{name: "empty password", body: map[string]any{"email": "staff@museum.org", "password": ""}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := postLogin(router, tc.body)
			require.Equal(t, http.StatusUnprocessableEntity, rec.Code)
			assert.Contains(t, rec.Header().Get("Content-Type"), httpserver.ProblemJSONContentType)

			var problem openapi.ProblemDetails
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &problem))
			assert.Equal(t, int32(422), problem.Status)
		})
	}
}
