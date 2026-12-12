package catalogo

import "testing"

// Comprueba que el inventario contiene las marcas iniciales.
func TestMostrarMarcas(t *testing.T) {

	inventario := NewInventario()
	marcas := inventario.MostrarMarcas()

	if len(marcas) != 3 {
		t.Fatal("Se esperaban tres marcas")
	}

	if marcas[0] != "Apple" || marcas[1] != "Samsung" || marcas[2] != "Xiaomi" {
		t.Error("Las marcas obtenidas no son correctas")
	}
}

// Comprueba la consulta de modelos por marca.
func TestConsultarModelos(t *testing.T) {

	inventario := NewInventario()
	modelos := inventario.ConsultarModelos("Apple")

	if len(modelos) != 2 {
		t.Fatal("Se esperaban dos modelos de Apple")
	}

	if modelos[0] != "iPhone 11" || modelos[1] != "iPhone 13" {
		t.Error("Los modelos obtenidos no son correctos")
	}
}

// Comprueba el registro de un nuevo celular.
func TestAgregarCelular(t *testing.T) {

	inventario := NewInventario()

	celular := NewCelular("Apple", "iPhone 14", 450, 5)

	if err := inventario.AgregarCelular(celular); err != nil {
		t.Fatal(err)
	}

	resultado, err := inventario.BuscarCelular("iPhone 14")

	if err != nil {
		t.Fatal(err)
	}

	if resultado.Precio() != 450 || resultado.Stock() != 5 {
		t.Error("Los datos del celular no coinciden")
	}
}

// Comprueba que no se puedan registrar modelos duplicados.
func TestCelularDuplicado(t *testing.T) {

	inventario := NewInventario()

	celular := NewCelular("Apple", "iPhone 13", 400, 4)

	if err := inventario.AgregarCelular(celular); err == nil {
		t.Error("El sistema permitió registrar un modelo duplicado")
	}
}

// Comprueba la actualización del precio y stock.
func TestModificarCelular(t *testing.T) {

	inventario := NewInventario()

	if err := inventario.ModificarCelular("iPhone 13", 350, 8); err != nil {
		t.Fatal(err)
	}

	celular, err := inventario.BuscarCelular("iPhone 13")

	if err != nil {
		t.Fatal(err)
	}

	if celular.Precio() != 350 || celular.Stock() != 8 {
		t.Error("La modificación no se realizó correctamente")
	}
}

// Comprueba que no se permitan datos negativos.
func TestDatosInvalidos(t *testing.T) {

	inventario := NewInventario()

	if err := inventario.ModificarCelular("iPhone 13", -100, 4); err == nil {
		t.Error("El sistema aceptó un precio negativo")
	}

	if err := inventario.ModificarCelular("iPhone 13", 400, -5); err == nil {
		t.Error("El sistema aceptó un stock negativo")
	}

	celular, err := inventario.BuscarCelular("iPhone 13")

	if err != nil {
		t.Fatal(err)
	}

	if celular.Precio() != 400 || celular.Stock() != 4 {
		t.Error("Los datos originales fueron alterados")
	}
}

// Comprueba la eliminación de un dispositivo.
func TestQuitarCelular(t *testing.T) {

	inventario := NewInventario()

	if err := inventario.QuitarCelular("iPhone 13"); err != nil {
		t.Fatal(err)
	}

	if _, err := inventario.BuscarCelular("iPhone 13"); err == nil {
		t.Error("El celular eliminado todavía existe")
	}
}

// Comprueba que una compra fallida no modifique el inventario.
func TestDescontarStockInvalido(t *testing.T) {

	inventario := NewInventario()

	cantidades := map[string]int{
		"iPhone 13":  2,
		"Galaxy S23": 100,
	}

	if _, err := inventario.DescontarStock(cantidades); err == nil {
		t.Fatal("Se permitió una compra con stock insuficiente")
	}

	celular, err := inventario.BuscarCelular("iPhone 13")

	if err != nil {
		t.Fatal(err)
	}

	if celular.Stock() != 4 {
		t.Error("Una compra fallida modificó el stock")
	}
}
