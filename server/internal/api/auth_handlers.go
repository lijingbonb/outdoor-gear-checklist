package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"gear-checklist-api/internal/auth"
	"gear-checklist-api/internal/jscompat"
	"gear-checklist-api/internal/store"
)

func (a *API) register(w http.ResponseWriter, r *http.Request) {
	fields, err := jsonObject(r)
	if err != nil {
		writeError(w, r, err)
		return
	}

	email, password := fields["email"], fields["password"]
	if !jscompat.IsValidEmail(email) {
		writeError(w, r, clientError(http.StatusBadRequest, msgEmailFormat))
		return
	}
	pw, isString := password.(string)
	if !isString || jscompat.StringLength(pw) < 6 {
		writeError(w, r, clientError(http.StatusBadRequest, msgPasswordShort))
		return
	}
	address := email.(string)

	if jscompat.HasUnpairedSurrogate(address) {
		writeError(w, r, errInternal)
		return
	}

	existing, err := a.store.FindUserByEmail(r.Context(), address)
	if err != nil {
		writeError(w, r, fmt.Errorf("查询邮箱失败: %w", err))
		return
	}
	if existing != nil {
		writeError(w, r, clientError(http.StatusConflict, msgEmailTaken))
		return
	}
	if jscompat.HasUnpairedSurrogate(pw) {
		writeError(w, r, errInternal)
		return
	}

	hash, err := auth.HashPassword(pw)
	if err != nil {
		writeError(w, r, err)
		return
	}
	user, err := a.store.CreateUser(r.Context(), address, hash)
	if errors.Is(err, store.ErrEmailTaken) {

		writeError(w, r, clientError(http.StatusConflict, msgEmailTaken))
		return
	}
	if err != nil {
		writeError(w, r, err)
		return
	}
	a.signedIn(w, r, http.StatusCreated, user)
}

func (a *API) login(w http.ResponseWriter, r *http.Request) {
	fields, err := jsonObject(r)
	if err != nil {
		writeError(w, r, err)
		return
	}

	email, password := fields["email"], fields["password"]
	pw, isString := password.(string)
	if !jscompat.IsValidEmail(email) || !isString {
		writeError(w, r, clientError(http.StatusBadRequest, msgLoginFormat))
		return
	}

	address := email.(string)

	if jscompat.HasUnpairedSurrogate(address) {
		writeError(w, r, errInternal)
		return
	}

	user, err := a.store.FindUserByEmail(r.Context(), address)
	if err != nil {
		writeError(w, r, fmt.Errorf("查询用户失败: %w", err))
		return
	}
	if user == nil {
		auth.BurnHashTime(pw)
		writeError(w, r, clientError(http.StatusUnauthorized, msgBadCredentials))
		return
	}
	if jscompat.HasUnpairedSurrogate(pw) {
		writeError(w, r, errInternal)
		return
	}
	if !auth.VerifyPassword(user.PasswordHash, pw) {
		writeError(w, r, clientError(http.StatusUnauthorized, msgBadCredentials))
		return
	}
	a.signedIn(w, r, http.StatusOK, *user)
}

type session struct {
	Token string     `json:"token"`
	User  publicUser `json:"user"`
}

type publicUser struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

func (a *API) signedIn(w http.ResponseWriter, r *http.Request, status int, user store.User) {
	token, err := a.tokens.Sign(user.ID)
	if err != nil {
		writeError(w, r, fmt.Errorf("签发登录凭证失败: %w", err))
		return
	}
	writeJSON(w, r, status, session{Token: token, User: publicUser{ID: user.ID, Email: user.Email}})
}

func jsonObject(r *http.Request) (map[string]any, error) {
	body, err := readBody(r)
	if err != nil {
		return nil, err
	}
	if len(body) == 0 {
		return map[string]any{}, nil
	}
	var value any
	if err := json.Unmarshal(body, &value); err != nil {
		return nil, errBadJSON
	}
	if fields, ok := value.(map[string]any); ok {
		return fields, nil
	}
	if _, ok := value.([]any); ok {
		return map[string]any{}, nil
	}
	return nil, errBadJSON
}
