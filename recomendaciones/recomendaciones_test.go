package recomendaciones

import (
	"testing"
	"tienda-celulares/catalogo"
)

// Comprueba la recomendacion para actividades laborales.
func TestRecomendacionTrabajo(t *testing.T) {

	inventario := catalogo.NewInventario()

	resultado, err := RecomendarCelulares(inventario, "trabajo")

	if err != nil {
		t.Fatal(err)
	}

	if resultado.Modelo != "iPhone 13" || resultado.Uso != "trabajo" {
		t.Error("La recomendación para trabajo no es correcta")
	}
}

// Comprueba la recomendacion para actividades academicas.
func TestRecomendacionEstudio(t *testing.T) {

	inventario := catalogo.NewInventario()

	resultado, err := RecomendarCelulares(inventario, "estudio")

	if err != nil {
		t.Fatal(err)
	}

	if resultado.Modelo != "Redmi Note 14" || resultado.Uso != "estudio" {
		t.Error("La recomendación para estudio no es correcta")
	}
}

// Comprueba la recomendacion para entretenimiento.
func TestRecomendacionEntretenimiento(t *testing.T) {

	inventario := catalogo.NewInventario()

	resultado, err := RecomendarCelulares(inventario, "entretenimiento")

	if err != nil {
		t.Fatal(err)
	}

	if resultado.Modelo != "Galaxy S23" || resultado.Uso != "entretenimiento" {
		t.Error("La recomendación para entretenimiento no es correcta")
	}
}

// Comprueba el rechazo de un tipo de uso inexistente.
func TestUsoInvalido(t *testing.T) {

	inventario := catalogo.NewInventario()

	if _, err := RecomendarCelulares(inventario, "fotografia"); err == nil {
		t.Error("El sistema aceptó un tipo de uso no válido")
	}
}

// Comprueba que las recomendaciones utilicen los datos actualizados.
func TestRecomendacionActualizada(t *testing.T) {

	inventario := catalogo.NewInventario()

	if err := inventario.ModificarCelular("iPhone 13", 350, 8); err != nil {
		t.Fatal(err)
	}

	resultado, err := RecomendarCelulares(inventario, "trabajo")

	if err != nil {
		t.Fatal(err)
	}

	if resultado.Precio != 350 || resultado.Stock != 8 {
		t.Error("La recomendación no contiene los datos actualizados")
	}
}

// Comprueba el manejo de errores si se elimina un celular recomendado.
func TestRecomendacionNoDisponible(t *testing.T) {

	inventario := catalogo.NewInventario()

	if err := inventario.QuitarCelular("iPhone 13"); err != nil {
		t.Fatal(err)
	}

	if _, err := RecomendarCelulares(inventario, "trabajo"); err == nil {
		t.Error("El sistema recomendó un celular inexistente")
	}
}
