package memory

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// Sessions is the session sub-client returned by [Client.Sessions].
type Sessions struct {
	client *Client
}

// CreateSessionRequest is the input to [Sessions.Create].
type CreateSessionRequest struct {
	Scopes ScopeSets `json:"scopes,omitempty"`
	// Metadata is a free-form JSON object attached to the session. Encode it
	// yourself (for example with json.Marshal) and pass the result here.
	Metadata rawObject `json:"metadata,omitempty"`
}

// Session is a conversational session in the context.
type Session struct {
	ID        string    `json:"id"`
	Scopes    ScopeSets `json:"scopes"`
	CreatedAt string    `json:"createdAt"`
}

// Create opens a new session, optionally scoped and carrying metadata.
func (s *Sessions) Create(ctx context.Context, req CreateSessionRequest) (*Session, error) {
	var out Session
	if err := s.client.doJSON(ctx, http.MethodPost, s.client.base+"/sessions", req, &out, false); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete removes a session and its turns.
func (s *Sessions) Delete(ctx context.Context, sessionID string) error {
	path := s.client.base + "/sessions/" + url.PathEscape(sessionID)
	return s.client.doJSON(ctx, http.MethodDelete, path, nil, nil, false)
}

// SessionContextResponse is the result of [Sessions.Context].
type SessionContextResponse struct {
	Context string `json:"context"`
}

// Context returns a composed context string scoped to a single session.
func (s *Sessions) Context(ctx context.Context, sessionID, query string) (*SessionContextResponse, error) {
	path := s.client.base + "/sessions/" + url.PathEscape(sessionID) + "/context"
	req := struct {
		Query string `json:"query"`
	}{Query: query}
	var out SessionContextResponse
	if err := s.client.doJSON(ctx, http.MethodPost, path, req, &out, false); err != nil {
		return nil, err
	}
	return &out, nil
}

// Turn is a single recorded turn within a session.
type Turn struct {
	ID        string   `json:"id"`
	Session   string   `json:"session"`
	Seq       int      `json:"seq"`
	Role      TurnRole `json:"role"`
	Content   string   `json:"content"`
	CreatedAt string   `json:"createdAt"`
}

// TurnListResponse is the result of [Sessions.Turns] and [Sessions.TurnsPage].
type TurnListResponse struct {
	Turns []Turn `json:"turns"`
}

// Turns returns the first page of turns recorded in a session, in sequence order.
func (s *Sessions) Turns(ctx context.Context, sessionID string) (*TurnListResponse, error) {
	return s.TurnsPage(ctx, sessionID, TurnsOptions{})
}

// TurnsOptions controls pagination for [Sessions.TurnsPage].
type TurnsOptions struct {
	// Limit is the maximum number of turns to return. Zero uses the server default of 100.
	Limit int
	// Offset is the number of turns to skip. Zero starts at the first turn.
	Offset int
}

func (o TurnsOptions) values() url.Values {
	q := url.Values{}
	if o.Limit > 0 {
		q.Set("limit", strconv.Itoa(o.Limit))
	}
	if o.Offset > 0 {
		q.Set("offset", strconv.Itoa(o.Offset))
	}
	return q
}

// TurnsPage lists turns in sequence order using the requested limit and offset.
func (s *Sessions) TurnsPage(ctx context.Context, sessionID string, opts TurnsOptions) (*TurnListResponse, error) {
	path := s.client.base + "/sessions/" + url.PathEscape(sessionID) + "/turns"
	var out TurnListResponse
	if err := s.client.getJSON(ctx, path, opts.values(), &out); err != nil {
		return nil, err
	}
	return &out, nil
}
