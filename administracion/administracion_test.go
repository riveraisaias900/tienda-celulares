package administracion

import (
	"testing"
	"tienda-celulares/catalogo"
)

// Comprueba el registro de un celular desde administracion.
func TestRegistrarCelular(t *testing.T) {

	inventario := catalogo.NewInventario()
	admin := NewAdministracion(inventario)

	err := admin.RegistrarCelular("Apple", "iPhone 14", 450, 5)

	if err != nil {
		t.Fatal(err)
	}

	celular, err := inventario.BuscarCelular("iPhone 14")

	if err != nil {
		t.Fatal(err)
	}

	if celular.Marca() != "Apple" ||
		celular.Modelo() != "iPhone 14" ||
		celular.Precio() != 450 ||
		celular.Stock() != 5 {
		t.Error("Los datos registrados no son correctos")
	}
}

// Comprueba que se rechacen registros con datos incorrectos.
func TestRegistroInvalido(t *testing.T) {

	inventario := catalogo.NewInventario()
	admin := NewAdministracion(inventario)

	if err := admin.RegistrarCelular("", "iPhone 14", 450, 5); err == nil {
		t.Error("Se permitió registrar un celular sin marca")
	}

	if err := admin.RegistrarCelular("Apple", "iPhone 14", -450, 5); err == nil {
		t.Error("Se permitió registrar un precio negativo")
	}

	if err := admin.RegistrarCelular("Apple", "iPhone 14", 450, -5); err == nil {
		t.Error("Se permitió registrar un stock negativo")
	}

	if _, err := inventario.BuscarCelular("iPhone 14"); err == nil {
		t.Error("Se registró un celular con datos incorrectos")
	}
}

// Comprueba la modificacion de un dispositivo existente.
func TestModificarCelular(t *testing.T) {

	inventario := catalogo.NewInventario()
	admin := NewAdministracion(inventario)

	if err := admin.ModificarCelular("iPhone 13", 350, 8); err != nil {
		t.Fatal(err)
	}

	celular, err := inventario.BuscarCelular("iPhone 13")

	if err != nil {
		t.Fatal(err)
	}

	if celular.Precio() != 350 || celular.Stock() != 8 {
		t.Error("No se actualizaron correctamente los datos")
	}
}

// Comprueba la eliminacion de un celular.
func TestEliminarCelular(t *testing.T) {

	inventario := catalogo.NewInventario()
	admin := NewAdministracion(inventario)

	if err := admin.EliminarCelular("iPhone 13"); err != nil {
		t.Fatal(err)
	}

	if _, err := inventario.BuscarCelular("iPhone 13"); err == nil {
		t.Error("El celular eliminado todavía existe")
	}
}

// Comprueba el manejo de errores con modelos inexistentes.
func TestCelularInexistente(t *testing.T) {

	inventario := catalogo.NewInventario()
	admin := NewAdministracion(inventario)

	if err := admin.ModificarCelular("iPhone 99", 400, 5); err == nil {
		t.Error("Se permitió modificar un celular inexistente")
	}

	if err := admin.EliminarCelular("iPhone 99"); err == nil {
		t.Error("Se permitió eliminar un celular inexistente")
	}
}
