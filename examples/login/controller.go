package loginrecipe

import (
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/livetemplate/livetemplate"
)

// >>> region:state
// AuthController holds shared state and dependencies.
// This is a singleton that persists across sessions.
type AuthController struct {
	tokens *tokenStore
	// live is the handler this controller runs in. Handler sets it after
	// tmpl.Handle returns, and SignOutEverywhere closes connections with it.
	live livetemplate.LiveHandler

	// For server-initiated updates (per-session)
	sessions map[string]livetemplate.Session
	mu       sync.Mutex
}

// AuthState is pure data, cloned per session.
// Contains only serializable fields for the auth UI.
type AuthState struct {
	Username      string
	IsLoggedIn    bool
	ServerMessage string
}

// <<< region:state

// >>> region:mount
// Mount reads who is signed in from the cookie authenticator, so the state
// never stores it. A signed-in connection joins the user's topic, which
// SignOutEverywhere closes.
func (c *AuthController) Mount(state AuthState, ctx *livetemplate.Context) (AuthState, error) {
	state.Username = ctx.UserID()
	state.IsLoggedIn = state.Username != ""
	if !state.IsLoggedIn {
		state.ServerMessage = ""
		return state, nil
	}
	return state, ctx.Subscribe(ctx.SelfTopic())
}

// <<< region:mount

// >>> region:login
// Login handles the "login" action.
func (c *AuthController) Login(state AuthState, ctx *livetemplate.Context) (AuthState, error) {
	username := ctx.GetString("username")
	password := ctx.GetString("password")

	// Field-level validation
	if username == "" {
		return state, livetemplate.NewFieldError("username", fmt.Errorf("username is required"))
	}
	if password == "" {
		return state, livetemplate.NewFieldError("password", fmt.Errorf("password is required"))
	}

	// Demo: accept any username with password "secret"
	if password != "secret" {
		ctx.SetFlash("error", "Invalid credentials")
		return state, nil
	}

	token, err := c.tokens.issue(username)
	if err != nil {
		return state, err
	}
	err = ctx.SetCookie(&http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   false, // Set to true in production with HTTPS
		SameSite: http.SameSiteStrictMode,
		MaxAge:   3600, // 1 hour
	})
	if err != nil {
		return state, fmt.Errorf("failed to set cookie: %w", err)
	}

	// Reload self (POST-Redirect-GET). The empty target is emitted as a
	// relative reference the browser resolves against the un-stripped
	// request URL, so this works at any mount without the recipe knowing
	// its own prefix. The new GET carries the cookie, so Mount sees the
	// user and the dashboard renders.
	return state, ctx.Redirect("", http.StatusSeeOther)
}

// <<< region:login

// >>> region:logout
// Logout signs out this browser: it forgets the token and deletes the cookie.
func (c *AuthController) Logout(state AuthState, ctx *livetemplate.Context) (AuthState, error) {
	if cookie, err := ctx.GetCookie(sessionCookie); err == nil {
		c.tokens.revoke(cookie.Value)
	}
	if err := ctx.DeleteCookie(sessionCookie); err != nil {
		return state, fmt.Errorf("failed to delete cookie: %w", err)
	}

	// Reload self: the login form renders again at the same mount.
	return state, ctx.Redirect("", http.StatusSeeOther)
}

// <<< region:logout

// >>> region:everywhere
// SignOutEverywhere signs the user out on every browser. It revokes the
// tokens first, so a closed page that reconnects arrives signed out, and
// then closes every connection on the user's topic.
func (c *AuthController) SignOutEverywhere(state AuthState, ctx *livetemplate.Context) (AuthState, error) {
	username := ctx.UserID()
	c.tokens.revokeUser(username)
	if err := ctx.DeleteCookie(sessionCookie); err != nil {
		return state, fmt.Errorf("failed to delete cookie: %w", err)
	}
	if err := c.live.Close(livetemplate.UserTopic(username), "signed out"); err != nil {
		return state, err
	}
	return state, ctx.Redirect("", http.StatusSeeOther)
}

// <<< region:everywhere

// ServerWelcome handles the "serverWelcome" action (server-initiated welcome messages).
// This is triggered by TriggerAction from sendWelcomeMessage.
func (c *AuthController) ServerWelcome(state AuthState, ctx *livetemplate.Context) (AuthState, error) {
	message := ctx.GetString("message")
	state.ServerMessage = message
	return state, nil
}

// >>> region:onconnect
// OnConnect is called when a WebSocket connection is established.
// This is a lifecycle method on the controller.
func (c *AuthController) OnConnect(state AuthState, ctx *livetemplate.Context) (AuthState, error) {
	session := ctx.Session()

	log.Printf("WebSocket connected (user: %s, logged_in: %v)", state.Username, state.IsLoggedIn)

	// Store session for server-initiated updates
	if state.IsLoggedIn && session != nil {
		c.mu.Lock()
		c.sessions[state.Username] = session
		c.mu.Unlock()

		// Send a welcome message from the server.
		// This demonstrates server-initiated updates after WebSocket connects.
		go c.sendWelcomeMessage(state.Username, session)
	}

	return state, nil
}

// OnDisconnect is called when a WebSocket connection is closed.
func (c *AuthController) OnDisconnect() {
	log.Printf("WebSocket disconnected")
}

// <<< region:onconnect

// >>> region:serverpush
// sendWelcomeMessage sends a server-initiated welcome message via WebSocket.
// This demonstrates pushing updates from server to client without user action.
func (c *AuthController) sendWelcomeMessage(username string, session livetemplate.Session) {
	// Small delay so the page fully renders first
	time.Sleep(500 * time.Millisecond)

	// Trigger server-initiated action that returns modified state with the welcome data.
	// This updates the state and sends the update to all user's connections.
	if err := session.TriggerAction("serverWelcome", map[string]interface{}{
		"message": fmt.Sprintf("Welcome %s! This message was pushed from the server at %s",
			username, time.Now().Format("15:04:05")),
	}); err != nil {
		log.Printf("Failed to send welcome message: %v", err)
	} else {
		log.Printf("Server-initiated welcome message sent to %s", username)
	}
}

// <<< region:serverpush
