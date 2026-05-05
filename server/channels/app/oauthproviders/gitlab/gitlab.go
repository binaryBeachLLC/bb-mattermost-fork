// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package oauthgitlab

import (
	"encoding/json"
	"errors"
	"io"
	"strconv"
	"strings"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/shared/mlog"
	"github.com/mattermost/mattermost/server/public/shared/request"
	"github.com/mattermost/mattermost/server/v8/einterfaces"
)

type GitLabProvider struct {
}

type GitLabUser struct {
	Id                int64  `json:"id"`
	Sub               string `json:"sub"` // binarybeachio: OIDC standard subject claim (Zitadel/OIDC providers)
	Username          string `json:"username"`
	Login             string `json:"login"`
	Email             string `json:"email"`
	Name              string `json:"name"`
	PreferredUsername string `json:"preferred_username"`
}

func init() {
	provider := &GitLabProvider{}
	einterfaces.RegisterOAuthProvider(model.UserAuthServiceGitlab, provider)
}

func userFromGitLabUser(logger mlog.LoggerIFace, glu *GitLabUser, settings *model.SSOSettings) *model.User {
	user := &model.User{}

	// set username in order of preference
	var username string
	if settings != nil && model.SafeDereference(settings.UsePreferredUsername) && glu.PreferredUsername != "" {
		// to maintain consistency with other providers, we split the username by @ (if present) and
		// take the first part (but only for the preferred username)
		username = strings.Split(glu.PreferredUsername, "@")[0]
	} else if glu.Username != "" {
		username = glu.Username
	} else if glu.Login != "" {
		username = glu.Login
	} else {
		// binarybeachio: OIDC providers (e.g. Zitadel) typically only return
		// `preferred_username`; fall through to it as a last resort.
		username = glu.PreferredUsername
	}
	user.Username = model.CleanUsername(logger, username)

	splitName := strings.Split(glu.Name, " ")
	if len(splitName) == 2 {
		user.FirstName = splitName[0]
		user.LastName = splitName[1]
	} else if len(splitName) >= 2 {
		user.FirstName = splitName[0]
		user.LastName = strings.Join(splitName[1:], " ")
	} else {
		user.FirstName = glu.Name
	}
	user.Email = glu.Email
	user.Email = strings.ToLower(user.Email)
	userId := glu.getAuthData()
	user.AuthData = &userId
	user.AuthService = model.UserAuthServiceGitlab

	return user
}

func gitLabUserFromJSON(data io.Reader) (*GitLabUser, error) {
	decoder := json.NewDecoder(data)
	var glu GitLabUser
	err := decoder.Decode(&glu)
	if err != nil {
		return nil, err
	}
	return &glu, nil
}

func (glu *GitLabUser) IsValid() error {
	// binarybeachio: accept either GitLab's numeric `id` or OIDC's string `sub`.
	if glu.Id == 0 && glu.Sub == "" {
		return errors.New("user id/sub can't both be empty")
	}

	if glu.Email == "" {
		return errors.New("user e-mail should not be empty")
	}

	return nil
}

func (glu *GitLabUser) getAuthData() string {
	// binarybeachio: prefer GitLab's numeric id when present; fall back to OIDC `sub`.
	if glu.Id != 0 {
		return strconv.FormatInt(glu.Id, 10)
	}
	return glu.Sub
}

func (gp *GitLabProvider) GetUserFromJSON(rctx request.CTX, data io.Reader, tokenUser *model.User, settings *model.SSOSettings) (*model.User, error) {
	glu, err := gitLabUserFromJSON(data)
	if err != nil {
		return nil, err
	}
	if err = glu.IsValid(); err != nil {
		return nil, err
	}

	return userFromGitLabUser(rctx.Logger(), glu, settings), nil
}

func (gp *GitLabProvider) GetSSOSettings(_ request.CTX, config *model.Config, service string) (*model.SSOSettings, error) {
	return &config.GitLabSettings, nil
}

func (gp *GitLabProvider) GetUserFromIdToken(_ request.CTX, idToken string) (*model.User, error) {
	return nil, nil
}

func (gp *GitLabProvider) IsSameUser(_ request.CTX, dbUser, oauthUser *model.User) bool {
	// binarybeachio: this comparison is what allows MM to AUTO-HEAL a user's
	// AuthData (sub) when the upstream Zitadel user gets deleted-and-recreated
	// (per `feedback_zitadel_user_delete_projection_orphans` in the
	// binarybeachio repo memory). When IsSameUser returns true here, the
	// caller in app/user.go:CreateOAuthUser updates the existing user's
	// AuthData to the new value via Store().User().UpdateAuthData(...) on
	// the next sign-in — no DB surgery needed.
	//
	// Two reasons we re-implemented this from scratch:
	//
	// 1. Upstream code was `dbUser.AuthData == oauthUser.AuthData`, which
	//    compares *string POINTER identity (not string content). For two
	//    distinct *model.User instances loaded independently, the pointers
	//    are always different even when the underlying strings match — so
	//    the strict-match path was effectively dead code. Reproduced
	//    2026-05-05 while debugging an "already attached to email" error
	//    on the recreated mgpauly Zitadel user.
	//
	// 2. We need a relaxed email-match fallback so that when the Zitadel
	//    sub changes (delete-and-recreate), MM still recognizes the same
	//    person and auto-heals AuthData. We trust the email claim because
	//    the platform invariant is "Zitadel users are operator-pre-created"
	//    (per `feedback_zitadel_no_jit_creation`) — an attacker cannot spin
	//    up a Zitadel user with someone else's email address.
	//
	// Without this patch, recreating a Zitadel user permanently locks the
	// MM user out of MM-side authentication: MM keeps the OLD sub in
	// users.authdata, every OIDC sign-in returns a different sub, MM falls
	// through to email lookup, IsSameUser returns false, and MM throws the
	// CreateOAuthUser "already attached" error forever — until someone
	// runs SQL to update authdata manually. Mine.5+ self-heals.
	//
	// See debrief: docs/services/auth-bridge/session-debrief-2026-05-04-edge-validation-and-logout.md

	// Strict OIDC sub match — string content, not pointer identity.
	if dbUser.AuthData != nil && oauthUser.AuthData != nil && *dbUser.AuthData == *oauthUser.AuthData {
		return true
	}
	// Relaxed email-match fallback (only when the existing DB user is
	// already a gitlab/OIDC-authed account — never reassign auth_service
	// implicitly).
	if dbUser.AuthService == model.UserAuthServiceGitlab &&
		dbUser.Email != "" &&
		dbUser.Email == oauthUser.Email {
		return true
	}
	return false
}
