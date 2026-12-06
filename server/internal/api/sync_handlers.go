package api

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"gear-checklist-api/internal/store"
)

func (a *API) requireAuth(next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := bearerToken(r.Header.Get("Authorization"))
		if token == "" {
			writeError(w, r, errNoToken)
			return
		}
		userID, err := a.tokens.Verify(token)
		if err != nil {
			writeError(w, r, errBadToken)
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), userIDKey{}, userID)))
		noteUser(r, userID)
	})
}

func bearerToken(header string) string {
	const prefix = "Bearer "
	if strings.HasPrefix(header, prefix) {
		return header[len(prefix):]
	}
	return ""
}

func (a *API) pull(w http.ResponseWriter, r *http.Request) {
	a.respondWithSync(w, r, userIDFrom(r.Context()))
}

func (a *API) push(w http.ResponseWriter, r *http.Request) {
	userID := userIDFrom(r.Context())
	body, err := readBody(r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	in, err := store.DecodePush(body, userID, a.now())
	if err != nil {
		writeError(w, r, badRequest(err))
		return
	}
	if err := a.store.Push(r.Context(), userID, in); err != nil {
		writeError(w, r, err)
		return
	}
	a.respondWithSync(w, r, userID)
}

func (a *API) softDelete(w http.ResponseWriter, r *http.Request) {
	userID := userIDFrom(r.Context())
	body, err := readBody(r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	in, err := store.DecodeDelete(body)
	if err != nil {
		writeError(w, r, badRequest(err))
		return
	}
	if err := a.store.SoftDelete(r.Context(), userID, in); err != nil {
		writeError(w, r, err)
		return
	}
	a.respondWithSync(w, r, userID)
}

func (a *API) respondWithSync(w http.ResponseWriter, r *http.Request, userID string) {
	data, err := a.store.Pull(r.Context(), userID)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, r, http.StatusOK, data)
}

func badRequest(err error) error {
	var inputErr *store.InputError
	if errors.As(err, &inputErr) {
		return clientError(http.StatusBadRequest, inputErr.Error())
	}
	return errBadJSON
}
