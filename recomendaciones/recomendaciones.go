package recomendaciones

import (
	"errors"
	"tienda-celulares/catalogo"
)

type Recomendador interface {
	Recomendar() string
}

type Trabajo struct{}

type Estudio struct{}

type Entretenimiento struct{}

func (t Trabajo) Recomendar() string {
	return "Para trabajo se sugiere:\n" +
		catalogo.VerDetalles("iPhone 13")
}

func (e Estudio) Recomendar() string {
	return "Para estudio se sugiere:\n" +
		catalogo.VerDetalles("Redmi Note 14")
}

func (e Entretenimiento) Recomendar() string {
	return "para un enfoque de entretenimiento se sugiere:\n" +
		catalogo.VerDetalles("Galaxy S23")
}

// Se selecciona dependiendo del uso que le dara el usuario al telefono
func RecomendarCelulares(uso string) (string, error) {

	var recomendador Recomendador

	switch uso {
	case "trabajo":
		recomendador = Trabajo{}

	case "estudio":
		recomendador = Estudio{}

	case "entretenimiento":
		recomendador = Entretenimiento{}

	default:
		return "", errors.New("El tipo de uso no es valido")
	}

	return recomendador.Recomendar(), nil
}
