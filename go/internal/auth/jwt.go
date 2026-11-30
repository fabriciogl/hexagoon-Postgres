// Package auth gera e valida os tokens JWT (autenticacao_acoes.py e
// token_role_validation.py).
//
// Claims, como no Python:
//
//	sub   – id do usuário
//	on    – IP do cliente que fez login (o token só vale para esse IP)
//	exp   – expiração (8 horas)
//	roles – siglas das roles diretas do usuário
package auth

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const Validade = 8 * time.Hour

var (
	ErrExpirado = errors.New("token expirado")
	ErrInvalido = errors.New("token inválido")
)

type Claims struct {
	UsuarioID int32
	IP        string
}

func metodo(algo string) (jwt.SigningMethod, error) {
	m := jwt.GetSigningMethod(algo)
	if m == nil {
		return nil, fmt.Errorf("algoritmo JWT não suportado: %s", algo)
	}
	return m, nil
}

// Gera cria o token. O "sub" é gravado como string (exigência da RFC 7519 e das
// versões recentes do PyJWT); na validação aceitamos também número, para continuar
// aceitando tokens emitidos pela versão Python.
func Gera(segredo, algo string, usuarioID int32, ip string, roles []string, agora time.Time) (string, time.Time, error) {
	m, err := metodo(algo)
	if err != nil {
		return "", time.Time{}, err
	}
	exp := agora.UTC().Add(Validade)
	if roles == nil {
		roles = []string{}
	}
	token, err := jwt.NewWithClaims(m, jwt.MapClaims{
		"sub":   strconv.Itoa(int(usuarioID)),
		"on":    ip,
		"exp":   exp.Unix(),
		"roles": roles,
	}).SignedString([]byte(segredo))
	return token, exp, err
}

func Valida(segredo, algo, token string) (Claims, error) {
	m, err := metodo(algo)
	if err != nil {
		return Claims{}, err
	}
	claims := jwt.MapClaims{}
	_, err = jwt.ParseWithClaims(token, claims, func(*jwt.Token) (any, error) {
		return []byte(segredo), nil
	}, jwt.WithValidMethods([]string{m.Alg()}), jwt.WithExpirationRequired())
	if errors.Is(err, jwt.ErrTokenExpired) {
		return Claims{}, ErrExpirado
	}
	if err != nil {
		return Claims{}, ErrInvalido
	}

	var id int64
	switch sub := claims["sub"].(type) {
	case string:
		id, err = strconv.ParseInt(sub, 10, 32)
	case float64:
		id = int64(sub)
	default:
		err = ErrInvalido
	}
	if err != nil {
		return Claims{}, ErrInvalido
	}
	ip, _ := claims["on"].(string)
	return Claims{UsuarioID: int32(id), IP: ip}, nil
}
