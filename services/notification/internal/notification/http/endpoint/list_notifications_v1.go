package endpoint

import "net/http"

func (e *Endpoint) ListNotificationsV1(w http.ResponseWriter, r *http.Request) {
	n, err := e.uc.List(r.Context())
	if err != nil {
		handleError(w, err)
		return
	}

	write(w, 200, n)
}
