package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/larkite/larkite/internal/models"
)

var ErrUnauthorized = errors.New("登录已失效，请重新授权")

// APIError represents a Feishu OpenAPI error response.
type APIError struct {
	Code int
	Msg  string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("飞书接口返回错误 (%d): %s", e.Code, e.Msg)
}

// FeishuClient is a cross-platform HTTP client for Feishu OpenAPI and OAuth.
type FeishuClient struct {
	httpClient *http.Client
	baseURL    string
	authURL    string
}

// NewFeishuClient creates a FeishuClient with sensible timeouts.
func NewFeishuClient() *FeishuClient {
	return &FeishuClient{
		httpClient: &http.Client{Timeout: 25 * time.Second},
		baseURL:    "https://open.feishu.cn",
		authURL:    "https://accounts.feishu.cn",
	}
}

// BuildAuthorizeURL constructs the Feishu OAuth 2.0 web authorization URL.
func (c *FeishuClient) BuildAuthorizeURL(appID, redirectURI, scopes, state string) string {
	u, _ := url.Parse(c.authURL + "/open-apis/authen/v1/authorize")
	q := u.Query()
	q.Set("client_id", appID)
	q.Set("response_type", "code")
	q.Set("redirect_uri", redirectURI)
	q.Set("scope", scopes)
	if state != "" {
		q.Set("state", state)
	}
	q.Set("prompt", "consent")
	u.RawQuery = q.Encode()
	return u.String()
}

// FetchUserAccessToken exchanges an OAuth authorization code for a user_access_token.
func (c *FeishuClient) FetchUserAccessToken(ctx context.Context, appID, appSecret, code, redirectURI string) (*models.TokenResponse, error) {
	payload := map[string]string{
		"grant_type":    "authorization_code",
		"client_id":     appID,
		"client_secret": appSecret,
		"code":          code,
		"redirect_uri":  redirectURI,
	}
	var resp models.TokenResponse
	if err := c.doJSON(ctx, http.MethodPost, c.baseURL+"/open-apis/authen/v2/oauth/token", "", payload, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		msg := resp.ErrorDescription
		if msg == "" {
			msg = resp.Error
		}
		if msg == "" {
			msg = resp.Msg
		}
		return nil, &APIError{Code: resp.Code, Msg: msg}
	}
	return &resp, nil
}

// RefreshUserAccessToken rotates a user_access_token using refresh_token.
func (c *FeishuClient) RefreshUserAccessToken(ctx context.Context, appID, appSecret, refreshToken string) (*models.TokenResponse, error) {
	payload := map[string]string{
		"grant_type":    "refresh_token",
		"client_id":     appID,
		"client_secret": appSecret,
		"refresh_token": refreshToken,
	}
	var resp models.TokenResponse
	if err := c.doJSON(ctx, http.MethodPost, c.baseURL+"/open-apis/authen/v2/oauth/token", "", payload, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		msg := resp.ErrorDescription
		if msg == "" {
			msg = resp.Error
		}
		if msg == "" {
			msg = resp.Msg
		}
		return nil, &APIError{Code: resp.Code, Msg: msg}
	}
	return &resp, nil
}

// FetchTenantAccessToken fetches an internal app tenant_access_token.
func (c *FeishuClient) FetchTenantAccessToken(ctx context.Context, appID, appSecret string) (string, int, error) {
	payload := map[string]string{
		"app_id":     appID,
		"app_secret": appSecret,
	}
	var resp models.TenantTokenResponse
	if err := c.doJSON(ctx, http.MethodPost, c.baseURL+"/open-apis/auth/v3/tenant_access_token/internal", "", payload, &resp); err != nil {
		return "", 0, err
	}
	if resp.Code != 0 || resp.TenantAccessToken == "" {
		return "", 0, &APIError{Code: resp.Code, Msg: resp.Msg}
	}
	return resp.TenantAccessToken, resp.Expire, nil
}

// FetchUserInfo fetches the authenticated user's profile.
func (c *FeishuClient) FetchUserInfo(ctx context.Context, token string) (*models.UserInfo, error) {
	var resp models.UserInfoResponse
	if err := c.doJSON(ctx, http.MethodGet, c.baseURL+"/open-apis/authen/v1/user_info", token, nil, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		return nil, &APIError{Code: resp.Code, Msg: resp.Msg}
	}
	if resp.Data == nil {
		return nil, errors.New("服务器响应缺少用户信息")
	}
	return resp.Data, nil
}

// FetchChatList retrieves a page of chats.
func (c *FeishuClient) FetchChatList(ctx context.Context, token, sortType, pageToken string, pageSize int) (*models.ChatListData, error) {
	if sortType == "" {
		sortType = "ByActiveTimeDesc"
	}
	if pageSize <= 0 {
		pageSize = 50
	}
	u, _ := url.Parse(c.baseURL + "/open-apis/im/v1/chats")
	q := u.Query()
	q.Set("page_size", strconv.Itoa(pageSize))
	q.Set("sort_type", sortType)
	if pageToken != "" {
		q.Set("page_token", pageToken)
	}
	u.RawQuery = q.Encode()

	var resp models.ChatListResponse
	if err := c.doJSON(ctx, http.MethodGet, u.String(), token, nil, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		return nil, &APIError{Code: resp.Code, Msg: resp.Msg}
	}
	if resp.Data == nil {
		return &models.ChatListData{}, nil
	}
	return resp.Data, nil
}

// FetchChatInfo retrieves detailed metadata for a single chat (including chat_mode).
func (c *FeishuClient) FetchChatInfo(ctx context.Context, token, chatID string) (*models.ChatItem, error) {
	endpoint := c.baseURL + "/open-apis/im/v1/chats/" + url.PathEscape(chatID)
	var resp models.ChatDetailResponse
	if err := c.doJSON(ctx, http.MethodGet, endpoint, token, nil, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		return nil, &APIError{Code: resp.Code, Msg: resp.Msg}
	}
	if resp.Data == nil {
		return nil, errors.New("服务器未返回群组详情")
	}
	return resp.Data, nil
}

// FetchChatMembers retrieves members of a chat.
func (c *FeishuClient) FetchChatMembers(ctx context.Context, token, chatID, pageToken string, pageSize int) (*models.ChatMemberListData, error) {
	if pageSize <= 0 {
		pageSize = 100
	}
	u, _ := url.Parse(c.baseURL + "/open-apis/im/v1/chats/" + url.PathEscape(chatID) + "/members")
	q := u.Query()
	q.Set("member_id_type", "open_id")
	q.Set("page_size", strconv.Itoa(pageSize))
	if pageToken != "" {
		q.Set("page_token", pageToken)
	}
	u.RawQuery = q.Encode()

	var resp models.ChatMemberListResponse
	if err := c.doJSON(ctx, http.MethodGet, u.String(), token, nil, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		return nil, &APIError{Code: resp.Code, Msg: resp.Msg}
	}
	if resp.Data == nil {
		return &models.ChatMemberListData{}, nil
	}
	return resp.Data, nil
}

// FetchChatMessages retrieves message history for a chat.
func (c *FeishuClient) FetchChatMessages(ctx context.Context, token, chatID, sortType, pageToken string, pageSize int) (*models.MessageListData, error) {
	if sortType == "" {
		sortType = "ByCreateTimeDesc"
	}
	if pageSize <= 0 {
		pageSize = 40
	}
	u, _ := url.Parse(c.baseURL + "/open-apis/im/v1/messages")
	q := u.Query()
	q.Set("container_id_type", "chat")
	q.Set("container_id", chatID)
	q.Set("sort_type", sortType)
	q.Set("page_size", strconv.Itoa(pageSize))
	if pageToken != "" {
		q.Set("page_token", pageToken)
	}
	u.RawQuery = q.Encode()

	var resp models.MessageListResponse
	if err := c.doJSON(ctx, http.MethodGet, u.String(), token, nil, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		return nil, &APIError{Code: resp.Code, Msg: resp.Msg}
	}
	if resp.Data == nil {
		return &models.MessageListData{}, nil
	}
	return resp.Data, nil
}

// SendTextMessage sends a text message to a chat_id or open_id.
func (c *FeishuClient) SendTextMessage(ctx context.Context, token, receiveIDType, receiveID, text string) (*models.MessageItem, error) {
	u, _ := url.Parse(c.baseURL + "/open-apis/im/v1/messages")
	q := u.Query()
	q.Set("receive_id_type", receiveIDType)
	u.RawQuery = q.Encode()

	contentBytes, _ := json.Marshal(map[string]string{"text": text})
	payload := map[string]string{
		"receive_id": receiveID,
		"msg_type":   "text",
		"content":    string(contentBytes),
	}

	var resp models.SingleMessageResponse
	if err := c.doJSON(ctx, http.MethodPost, u.String(), token, payload, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		return nil, &APIError{Code: resp.Code, Msg: resp.Msg}
	}
	if resp.Data == nil {
		return nil, errors.New("服务器未返回发送结果")
	}
	return resp.Data, nil
}

// ReplyTextMessage replies to an existing message.
func (c *FeishuClient) ReplyTextMessage(ctx context.Context, token, messageID, text string) (*models.MessageItem, error) {
	endpoint := c.baseURL + "/open-apis/im/v1/messages/" + url.PathEscape(messageID) + "/reply"
	contentBytes, _ := json.Marshal(map[string]string{"text": text})
	payload := map[string]string{
		"msg_type": "text",
		"content":  string(contentBytes),
	}

	var resp models.SingleMessageResponse
	if err := c.doJSON(ctx, http.MethodPost, endpoint, token, payload, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		return nil, &APIError{Code: resp.Code, Msg: resp.Msg}
	}
	if resp.Data == nil {
		return nil, errors.New("服务器未返回回复结果")
	}
	return resp.Data, nil
}

// RecallMessage recalls a sent message.
func (c *FeishuClient) RecallMessage(ctx context.Context, token, messageID string) error {
	endpoint := c.baseURL + "/open-apis/im/v1/messages/" + url.PathEscape(messageID)
	var resp struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
	}
	if err := c.doJSON(ctx, http.MethodDelete, endpoint, token, nil, &resp); err != nil {
		return err
	}
	if resp.Code != 0 {
		return &APIError{Code: resp.Code, Msg: resp.Msg}
	}
	return nil
}

// RawResponse holds the result of an OpenAPI debugger call.
type RawResponse struct {
	StatusCode int
	ElapsedMs  float64
	Body       string
}

// ExecuteRawRequest executes an arbitrary OpenAPI request for the debugger console.
func (c *FeishuClient) ExecuteRawRequest(ctx context.Context, token, method, endpoint string, body string) (*RawResponse, error) {
	var bodyReader io.Reader
	if body != "" && (method == http.MethodPost || method == http.MethodPut || method == http.MethodPatch) {
		bodyReader = bytes.NewBufferString(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, bodyReader)
	if err != nil {
		return nil, err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if bodyReader != nil {
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
	}

	start := time.Now()
	resp, err := c.httpClient.Do(req)
	elapsed := float64(time.Since(start).Microseconds()) / 1000.0
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	rawBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var pretty bytes.Buffer
	formatted := string(rawBytes)
	if json.Indent(&pretty, rawBytes, "", "  ") == nil {
		formatted = pretty.String()
	}

	return &RawResponse{
		StatusCode: resp.StatusCode,
		ElapsedMs:  elapsed,
		Body:       formatted,
	}, nil
}

func (c *FeishuClient) doJSON(ctx context.Context, method, endpoint, token string, payload any, out any) error {
	var bodyReader io.Reader
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		bodyReader = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, endpoint, bodyReader)
	if err != nil {
		return err
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		return ErrUnauthorized
	}

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	return json.Unmarshal(raw, out)
}
