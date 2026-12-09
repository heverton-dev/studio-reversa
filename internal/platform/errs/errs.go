package errs

import "errors"

var (
	ErrNotFound           = errors.New("recurso nao encontrado")
	ErrConflict           = errors.New("conflito de estado")
	ErrForbidden          = errors.New("operacao nao permitida")
	ErrUnauthorized       = errors.New("nao autenticado")
	ErrValidation         = errors.New("dados invalidos")
	ErrPreconditionFailed = errors.New("pre-condicao nao atendida")
)
