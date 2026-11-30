package state

import (
	"testing"

	"github.com/larkite/larkite/internal/models"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestExtractAuthCode(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"abc123", "abc123"},
		{"http://127.0.0.1:8989/callback?code=xyz789&state=larkite", "xyz789"},
		{"code=hello999&state=1", "hello999"},
		{"   ", ""},
	}
	for _, c := range cases {
		if got := ExtractAuthCode(c.input); got != c.want {
			t.Fatalf("ExtractAuthCode(%q) = %q, want %q", c.input, got, c.want)
		}
	}
}

func TestMultiCredentialsAndImmutableAccountBinding(t *testing.T) {
	var app *AppState
	nsgotest.Start(t, func(cx *core.Scope) core.Node {
		app = NewAppState(cx)
		return core.View{}
	})

	// 1. Save two credentials; first becomes default automatically.
	c1 := app.SaveCredential(models.AppCredential{
		Name:      "凭证一",
		AppID:     "cli_app_one",
		AppSecret: "sec_one",
	})
	c2 := app.SaveCredential(models.AppCredential{
		Name:      "凭证二",
		AppID:     "cli_app_two",
		AppSecret: "sec_two",
	})

	creds := app.Credentials.Get()
	if len(creds) != 2 {
		t.Fatalf("expected 2 credentials, got %d", len(creds))
	}
	def, ok := app.DefaultCredential()
	if !ok || def.ID != c1.ID {
		t.Fatalf("expected default credential %s, got %+v", c1.ID, def)
	}

	// 2. Switch default to c2.
	app.SetDefaultCredential(c2.ID)
	def, ok = app.DefaultCredential()
	if !ok || def.ID != c2.ID {
		t.Fatalf("expected default credential %s after SetDefaultCredential, got %+v", c2.ID, def)
	}

	// 3. Log in an account bound to c1.
	app.completeLogin(models.UserSession{
		TokenType:   models.TokenTypeUserAccess,
		AccessToken: "tok_1",
		User:        &models.UserInfo{OpenID: "ou_user_1", Name: "张三"},
	}, c1.ToAppConfig(), c1.ID)

	accs := app.Accounts.Get()
	if len(accs) != 1 || accs[0].CredentialID != c1.ID {
		t.Fatalf("expected account bound to %s, got %+v", c1.ID, accs)
	}

	// 4. Re-login same account with c2 must keep binding immutable to c1.
	app.completeLogin(models.UserSession{
		TokenType:   models.TokenTypeUserAccess,
		AccessToken: "tok_1_new",
		User:        &models.UserInfo{OpenID: "ou_user_1", Name: "张三"},
	}, c2.ToAppConfig(), c2.ID)

	accs = app.Accounts.Get()
	if len(accs) != 1 || accs[0].CredentialID != c1.ID {
		t.Fatalf("expected immutable binding to %s, got %s", c1.ID, accs[0].CredentialID)
	}

	// 5. Deleting a bound credential directly must fail.
	if err := app.DeleteCredential(c1.ID); err == nil {
		t.Fatalf("expected DeleteCredential(%s) to fail while account is bound", c1.ID)
	}

	// 6. ForceDeleteCredential logs out bound accounts and deletes the credential.
	app.ForceDeleteCredential(c1.ID)
	if len(app.Accounts.Get()) != 0 {
		t.Fatalf("expected bound account to be logged out, got %d", len(app.Accounts.Get()))
	}
	if app.ActiveAccountID.Get() != "" || app.Session.Get() != nil {
		t.Fatalf("expected active session to be cleared")
	}
	if len(app.Credentials.Get()) != 1 || app.Credentials.Get()[0].ID != c2.ID {
		t.Fatalf("expected only %s to remain", c2.ID)
	}

	// 7. Deleting unbound c2 succeeds.
	if err := app.DeleteCredential(c2.ID); err != nil {
		t.Fatalf("expected DeleteCredential(%s) to succeed, got %v", c2.ID, err)
	}
	if len(app.Credentials.Get()) != 0 {
		t.Fatalf("expected 0 credentials remaining, got %d", len(app.Credentials.Get()))
	}
}

func TestBrandBindingAndAccountBaseURLSwitching(t *testing.T) {
	var app *AppState
	nsgotest.Start(t, func(cx *core.Scope) core.Node {
		app = NewAppState(cx)
		return core.View{}
	})

	feishuCred := app.SaveCredential(models.AppCredential{
		Name:      "国内飞书应用",
		Brand:     models.BrandFeishu,
		AppID:     "cli_feishu_1",
		AppSecret: "sec_feishu_1",
	})
	larkCred := app.SaveCredential(models.AppCredential{
		Name:      "海外 Lark 应用",
		Brand:     models.BrandLark,
		AppID:     "cli_lark_1",
		AppSecret: "sec_lark_1",
	})

	// Log in Feishu account bound to feishuCred.
	app.completeLogin(models.UserSession{
		TokenType:   models.TokenTypeUserAccess,
		AccessToken: "tok_feishu",
		User:        &models.UserInfo{OpenID: "ou_feishu_user", Name: "飞书用户"},
	}, feishuCred.ToAppConfig(), feishuCred.ID)

	if got := app.Client.BaseURL(); got != "https://open.feishu.cn" {
		t.Fatalf("expected Feishu baseURL, got %q", got)
	}

	// Log in Lark account bound to larkCred.
	app.completeLogin(models.UserSession{
		TokenType:   models.TokenTypeUserAccess,
		AccessToken: "tok_lark",
		User:        &models.UserInfo{OpenID: "ou_lark_user", Name: "Lark User"},
	}, larkCred.ToAppConfig(), larkCred.ID)

	if got := app.Client.BaseURL(); got != "https://open.larksuite.com" {
		t.Fatalf("expected Lark baseURL after login, got %q", got)
	}
	if got := app.Client.AuthURL(); got != "https://accounts.larksuite.com" {
		t.Fatalf("expected Lark authURL after login, got %q", got)
	}

	// Switch back to Feishu account -> baseURL must switch to open.feishu.cn.
	app.SwitchAccount("ou_feishu_user")
	if got := app.Client.BaseURL(); got != "https://open.feishu.cn" {
		t.Fatalf("expected Feishu baseURL after SwitchAccount, got %q", got)
	}

	// Switch back to Lark account -> baseURL must switch to open.larksuite.com.
	app.SwitchAccount("ou_lark_user")
	if got := app.Client.BaseURL(); got != "https://open.larksuite.com" {
		t.Fatalf("expected Lark baseURL after SwitchAccount, got %q", got)
	}
}
