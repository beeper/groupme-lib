// Package groupme defines a client capable of executing API commands for the GroupMe chat service
package groupme

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strconv"
)

// GroupMe documentation: https://dev.groupme.com/docs/v3#chats

/*//////// Endpoints ////////*/
const (
	// Used to build other endpoints
	chatsEndpointRoot = "/chats"

	indexChatsEndpoint = chatsEndpointRoot // GET
)

// IndexChatsQuery defines the optional URL parameters for IndexChats
type IndexChatsQuery struct {
	// Page Number
	Page int `json:"page"`
	// Number of chats per page
	PerPage int `json:"per_page"`
}

// IndexChats - Returns a paginated list of direct message chats, or
// conversations, sorted by updated_at descending.
func (c *Client) IndexChats(ctx context.Context, req *IndexChatsQuery) ([]*Chat, error) {
	httpReq, err := http.NewRequest("GET", c.endpointBase+indexChatsEndpoint, nil)
	if err != nil {
		return nil, err
	}

	URL := httpReq.URL
	query := URL.Query()
	if req != nil {
		if req.Page > 0 {
			query.Set("page", strconv.Itoa(req.Page))
		}
		if req.PerPage > 0 {
			query.Set("per_page", strconv.Itoa(req.PerPage))
		}
	}
	URL.RawQuery = query.Encode()

	var resp []*Chat
	err = c.doWithAuthToken(ctx, httpReq, &resp)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

const pinnedConversationsEndpoint = "https://api.groupme.com/v4/pinned_conversations"

type pinnedConversations struct {
	PinnedConversationIDs []ID `json:"pinned_conversation_ids"`
}

func (c *Client) IndexPinnedConversations(ctx context.Context) ([]ID, error) {
	httpReq, err := http.NewRequest("GET", pinnedConversationsEndpoint, nil)
	if err != nil {
		return nil, err
	}
	var resp pinnedConversations
	err = c.doWithAuthToken(ctx, httpReq, &resp)
	if err != nil {
		return nil, err
	}
	return resp.PinnedConversationIDs, nil
}

func (c *Client) UpdatePinnedConversations(ctx context.Context, ids []ID) error {
	if ids == nil {
		ids = []ID{}
	}
	jsonBytes, err := json.Marshal(&pinnedConversations{PinnedConversationIDs: ids})
	if err != nil {
		return err
	}
	httpReq, err := http.NewRequest("PUT", pinnedConversationsEndpoint, bytes.NewBuffer(jsonBytes))
	if err != nil {
		return err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	return c.doWithAuthToken(ctx, httpReq, nil)
}

func (c *Client) IndexRelations(ctx context.Context) ([]*User, error) {
	httpReq, err := http.NewRequest("GET", "https://api.groupme.com/v4"+"/relationships", nil)
	if err != nil {
		return nil, err
	}

	URL := httpReq.URL
	query := URL.Query()

	query.Set("include_blocked", "true")
	URL.RawQuery = query.Encode()

	var resp []*User
	err = c.doWithAuthToken(ctx, httpReq, &resp)
	if err != nil {
		return nil, err
	}

	return resp, nil
}
