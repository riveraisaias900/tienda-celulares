package recomendaciones

import (
	"errors"
	"strings"
	"tienda-celulares/catalogo"
)

// Recomendacion contiene los datos que se enviarán mediante JSON.
type Recomendacion struct {
	Uso     string  `json:"uso"`
	Mensaje string  `json:"mensaje"`
	Marca   string  `json:"marca"`
	Modelo  string  `json:"modelo"`
	Precio  float64 `json:"precio"`
	Stock   int     `json:"stock"`
}

// Recomendador define el comportamiento común de las recomendaciones.
type Recomendador interface {
	Recomendar(inventario *catalogo.Inventario) (Recomendacion, error)
}

// Cada struct representa un tipo de uso del dispositivo.
type Trabajo struct{}

type Estudio struct{}

type Entretenimiento struct{}

// generarRecomendacion consulta los datos actuales del inventario
// y construye una respuesta preparada para JSON.
func generarRecomendacion(inventario *catalogo.Inventario, uso string, modelo string, mensaje string) (Recomendacion, error) {

	celular, err := inventario.BuscarCelular(modelo)

	if err != nil {
		return Recomendacion{}, err
	}

	return Recomendacion{
		Uso:     uso,
		Mensaje: mensaje,
		Marca:   celular.Marca(),
		Modelo:  celular.Modelo(),
		Precio:  celular.Precio(),
		Stock:   celular.Stock(),
	}, nil
}

// Recomendar selecciona un dispositivo para actividades laborales.
func (t Trabajo) Recomendar(inventario *catalogo.Inventario) (Recomendacion, error) {
	return generarRecomendacion(
		inventario,
		"trabajo",
		"iPhone 13",
		"Para trabajo se sugiere el siguiente dispositivo",
	)
}

// Recomendar selecciona un dispositivo para actividades académicas.
func (e Estudio) Recomendar(inventario *catalogo.Inventario) (Recomendacion, error) {
	return generarRecomendacion(
		inventario,
		"estudio",
		"Redmi Note 14",
		"Para estudio se sugiere el siguiente dispositivo",
	)
}

// Recomendar selecciona un dispositivo para entretenimiento.
func (e Entretenimiento) Recomendar(inventario *catalogo.Inventario) (Recomendacion, error) {
	return generarRecomendacion(
		inventario,
		"entretenimiento",
		"Galaxy S23",
		"Para entretenimiento se sugiere el siguiente dispositivo",
	)
}

// RecomendarCelulares selecciona una implementación de la interfaz
// dependiendo del uso indicado por el usuario.
func RecomendarCelulares(inventario *catalogo.Inventario, uso string) (Recomendacion, error) {

	var recomendador Recomendador

	uso = strings.ToLower(strings.TrimSpace(uso))

	switch uso {

	case "trabajo":
		recomendador = Trabajo{}

	case "estudio":
		recomendador = Estudio{}

	case "entretenimiento":
		recomendador = Entretenimiento{}

	default:
		return Recomendacion{}, errors.New("el tipo de uso no es válido")
	}

	return recomendador.Recomendar(inventario)
}
