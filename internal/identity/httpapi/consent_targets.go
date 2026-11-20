package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/consenttargets"
	"github.com/zhangzongchu2019/dingwei/internal/identity"
)

func (a *API) consentDenied(r *http.Request, actor, reason string) {
	if store, ok := a.ConsentPolicies.(interface {
		RecordDenied(context.Context, string, string, string) error
	}); ok && a.ConsentTenant != "" {
		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		defer cancel()
		// Failure still denies the request. Never log raw database errors or any
		// request fields; the normal accepted-change path fails closed on audit.
		_ = store.RecordDenied(ctx, actor, a.ConsentTenant, reason)
	}
}

func consentError(w http.ResponseWriter, err error) {
	status := http.StatusServiceUnavailable
	switch {
	case errors.Is(err, consenttargets.ErrForbidden):
		status = http.StatusForbidden
	case errors.Is(err, consenttargets.ErrInvalid), errors.Is(err, consenttargets.ErrCapacity):
		status = http.StatusBadRequest
	case errors.Is(err, consenttargets.ErrRevision), errors.Is(err, consenttargets.ErrTarget):
		status = http.StatusConflict
	}
	code, hint := consenttargets.PublicError(err)
	writeErr(w, status, code, map[string]any{"message": hint})
}

func (a *API) consentTargets(w http.ResponseWriter, r *http.Request) {
	if len(r.Header.Values("Authorization")) != 0 {
		a.consentDenied(r, "", "bearer_forbidden")
		writeErr(w, 403, "forbidden", nil)
		return
	}
	if c, err := r.Cookie(SessionCookie); err != nil || c.Value == "" {
		a.consentDenied(r, "", "unauthenticated")
		writeErr(w, 401, "unauthenticated", nil)
		return
	}
	entered := false
	capture := &consentStatus{ResponseWriter: w}
	a.console(func(w http.ResponseWriter, r *http.Request, actor string) {
		entered = true
		a.editConsentTargets(w, r, actor)
	})(capture, r)
	if !entered {
		reason := "unauthenticated"
		if capture.status == http.StatusForbidden {
			reason = "forbidden"
		}
		a.consentDenied(r, "", reason)
	}
}

// Capture only the status, never a response/request body or a credential.
type consentStatus struct {
	http.ResponseWriter
	status int
}

func (w *consentStatus) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
	}
	w.ResponseWriter.WriteHeader(status)
}
func (w *consentStatus) Write(body []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(body)
}

func (a *API) editConsentTargets(w http.ResponseWriter, r *http.Request, actor string) {
	if a.Svc == nil || a.Svc.Store == nil {
		consentError(w, consenttargets.ErrUnavailable)
		return
	}
	u, err := a.Svc.Store.GetUser(r.Context(), actor)
	if err != nil || u == nil || u.State != identity.UserActive || u.Type != identity.UserPlatformAdmin {
		a.consentDenied(r, actor, "forbidden")
		writeErr(w, 403, "forbidden", nil)
		return
	}
	// A valid administrator may not turn an arbitrary path tenant into a
	// trusted Feishu tenant. A tenant registry is not introduced by this slice.
	if a.ConsentTenant == "" || r.PathValue("tenant") != a.ConsentTenant {
		a.consentDenied(r, actor, "tenant_scope")
		writeErr(w, 403, "forbidden", nil)
		return
	}
	if a.ConsentPolicies == nil {
		consentError(w, consenttargets.ErrUnavailable)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if r.Method == http.MethodGet {
		policy, err := a.ConsentPolicies.ReadForAdmin(ctx, actor, a.ConsentTenant)
		if err != nil {
			if errors.Is(err, consenttargets.ErrForbidden) {
				a.consentDenied(r, actor, "forbidden")
			}
			consentError(w, err)
			return
		}
		writeJSON(w, 200, map[string]any{"policy": policy, "max_targets": consenttargets.MaxTargets})
		return
	}
	edit, err := decodeConsentEdit(w, r)
	if err != nil {
		a.consentDenied(r, actor, "invalid_request")
		consentError(w, err)
		return
	}
	policy, err := a.ConsentPolicies.Replace(ctx, actor, a.ConsentTenant, *edit.Revision, edit.IDs, edit.Reason)
	if err != nil {
		consentError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"policy": policy, "max_targets": consenttargets.MaxTargets})
}

type consentEdit struct {
	Revision *int64
	IDs      []string
	Reason   string
}

func decodeConsentEdit(w http.ResponseWriter, r *http.Request) (consentEdit, error) {
	var edit consentEdit
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
	token, err := d.Token()
	if err != nil || token != json.Delim('{') {
		return edit, consenttargets.ErrInvalid
	}
	seen := map[string]bool{}
	for d.More() {
		token, err = d.Token()
		if err != nil {
			return edit, consenttargets.ErrInvalid
		}
		key, ok := token.(string)
		if !ok || seen[key] {
			return edit, consenttargets.ErrInvalid
		}
		seen[key] = true
		switch key {
		case "expected_revision":
			err = d.Decode(&edit.Revision)
		case "agent_ids":
			err = d.Decode(&edit.IDs)
		case "reason":
			err = d.Decode(&edit.Reason)
		default:
			return edit, consenttargets.ErrInvalid
		}
		if err != nil {
			return edit, consenttargets.ErrInvalid
		}
	}
	if token, err = d.Token(); err != nil || token != json.Delim('}') {
		return edit, consenttargets.ErrInvalid
	}
	if _, err = d.Token(); err != io.EOF || edit.Revision == nil || edit.IDs == nil {
		return edit, consenttargets.ErrInvalid
	}
	return edit, nil
}
