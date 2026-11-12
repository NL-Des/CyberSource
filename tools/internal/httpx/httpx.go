// Package httpx regroupe les requêtes HTTP communes aux commandes : en-têtes,
// limite de taille et messages d'erreur lisibles.
package httpx

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// MaxBody est la taille maximale lue dans une réponse.
const MaxBody = 32 << 20 // 32 Mo

// StatusError est renvoyée quand le serveur répond avec un code hors 2xx.
type StatusError struct {
	Code   int
	Status string
}

func (e *StatusError) Error() string { return "HTTP " + e.Status }

// Do envoie req et rend lisibles les erreurs réseau (délai dépassé, DNS…).
func Do(c *http.Client, req *http.Request) (*http.Response, error) {
	resp, err := c.Do(req)
	if err != nil {
		var uerr *url.Error
		if errors.As(err, &uerr) {
			if uerr.Timeout() {
				return nil, fmt.Errorf("délai dépassé (%s)", c.Timeout)
			}
			return nil, uerr.Err
		}
		return nil, err
	}
	return resp, nil
}

// Get télécharge rawURL avec le User-Agent et les en-têtes donnés. Une réponse
// hors 2xx donne une *StatusError.
func Get(ctx context.Context, c *http.Client, rawURL, userAgent string, header map[string]string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	for k, v := range header {
		req.Header.Set(k, v)
	}
	resp, err := Do(c, req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, &StatusError{Code: resp.StatusCode, Status: resp.Status}
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, MaxBody))
	if err != nil {
		return nil, fmt.Errorf("lecture de la réponse : %v", err)
	}
	return data, nil
}
