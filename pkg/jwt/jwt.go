package jwt

import jwtLib "github.com/golang-jwt/jwt/v5"

type JWTData struct {
	Email string
}

type jwt struct {
	secret string
}

func NewJWT(secret string) *jwt {
	return &jwt{
		secret: secret,
	}
}

func (j *jwt) Create(data JWTData) (string, error) {
	t := jwtLib.NewWithClaims(jwtLib.SigningMethodES256, jwtLib.MapClaims{
		"email": data.Email,
	})
	s, err := t.SignedString([]byte(j.secret))
	if err != nil {
		return "", err
	}
	return s, nil
}

func (j *jwt) Parse(token string) (bool, *JWTData) {
	t, err := jwtLib.Parse(token, func(t *jwtLib.Token) (any, error) {
		return []byte(j.secret), nil
	})
	if err != nil {
		return false, nil
	}
	email := t.Claims.(jwtLib.MapClaims)["email"]
	return t.Valid, &JWTData{
		Email: email.(string),
	}
}
