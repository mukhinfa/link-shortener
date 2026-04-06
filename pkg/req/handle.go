package req

import (
	"net/http"

	"github.com/muhinfa/link-shortener/pkg/res"
)

func HandleBody[T any](w *http.ResponseWriter, r *http.Request) (*T, error) {
	var body T
	body, err := decode[T](r.Body)
	if err != nil {
		res.JSON(*w, http.StatusBadRequest, err.Error())
		return nil, err
	}
	if err := isValid(body); err != nil {
		res.JSON(*w, http.StatusBadRequest, err.Error())
		return nil, err
	}
	return &body, nil
}
