package email

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const resendEndpoint = "https://api.resend.com/emails"

type ResendMailer struct {
	apiKey string
	from   string
	client *http.Client
}

func NewResendMailer(apiKey, from string) *ResendMailer {
	return &ResendMailer{
		apiKey: strings.TrimSpace(apiKey),
		from:   strings.TrimSpace(from),
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

func (m *ResendMailer) Enabled() bool {
	return m != nil && m.apiKey != "" && m.from != ""
}

func (m *ResendMailer) SendInvite(ctx context.Context, to, inviteURL string) error {
	if !m.Enabled() {
		return fmt.Errorf("resend mailer not configured")
	}

	payload := map[string]any{
		"from":    m.from,
		"to":      []string{strings.TrimSpace(to)},
		"subject": "💛 Te invitaron a compartir Checkco",
		"html": fmt.Sprintf(`
<div style="margin:0;padding:0;background:#fff7ed;font-family:Arial,Helvetica,sans-serif;color:#3f2f24;">
  <div style="max-width:560px;margin:0 auto;padding:32px 20px;">
    <div style="background:#ffffff;border-radius:24px;padding:32px;border:1px solid #fed7aa;box-shadow:0 10px 30px rgba(124,45,18,0.08);">
      <div style="font-size:32px;line-height:1;margin-bottom:16px;">💛</div>
      <h1 style="margin:0 0 12px;font-size:26px;line-height:1.25;color:#7c2d12;">Alguien quiere compartir Checkco contigo</h1>
      <p style="margin:0 0 18px;font-size:16px;line-height:1.6;">
        Te invitaron a crear un espacio de pareja para organizar tareas, apoyarse y celebrar juntos cada pequeño avance.
      </p>
      <p style="margin:0 0 24px;font-size:16px;line-height:1.6;">
        En Checkco cada quien puede llevar sus pendientes, ver cómo va su pareja y hacer equipo sin perder de vista lo suyo.
      </p>
      <a href="%s" style="display:inline-block;background:#f97316;color:#ffffff;text-decoration:none;font-weight:bold;padding:14px 22px;border-radius:999px;font-size:16px;">
        Aceptar invitación
      </a>
      <p style="margin:28px 0 8px;font-size:13px;line-height:1.5;color:#8a6b5a;">
        Si el botón no funciona, copia y pega este enlace en tu navegador:
      </p>
      <p style="margin:0;font-size:13px;line-height:1.5;word-break:break-all;color:#9a3412;">%s</p>
    </div>
    <p style="text-align:center;margin:18px 0 0;font-size:12px;color:#9a8a7a;">
      Checkco · un lugar para avanzar en pareja
    </p>
  </div>
</div>`, inviteURL, inviteURL),
		"text": fmt.Sprintf("Te invitaron a Checkco 💛\n\nAlguien quiere compartir contigo un espacio de pareja para organizar tareas, apoyarse y celebrar avances juntos.\n\nAcepta la invitación aquí: %s\n\nCheckco · un lugar para avanzar en pareja", inviteURL),
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, resendEndpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+m.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := m.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("resend returned status %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}
	return nil
}
