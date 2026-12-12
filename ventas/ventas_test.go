package ventas

import (
	"testing"
	"tienda-celulares/catalogo"
)

// Comprueba que un producto pueda agregarse al carrito.
func TestAgregarAlCarrito(t *testing.T) {

	inventario := catalogo.NewInventario()
	carrito := NewCarrito(inventario)

	if err := carrito.AgregarAlCarrito("iPhone 13", 2); err != nil {
		t.Fatal(err)
	}

	resumen, err := carrito.MostrarCarrito()

	if err != nil {
		t.Fatal(err)
	}

	if len(resumen.Productos) != 1 {
		t.Fatal("Se esperaba un producto en el carrito")
	}

	if resumen.Productos[0].Cantidad != 2 {
		t.Error("La cantidad agregada no es correcta")
	}
}

// Comprueba la acumulacion de cantidades del mismo modelo.
func TestAcumularProductos(t *testing.T) {

	inventario := catalogo.NewInventario()
	carrito := NewCarrito(inventario)

	if err := carrito.AgregarAlCarrito("iPhone 13", 1); err != nil {
		t.Fatal(err)
	}

	if err := carrito.AgregarAlCarrito("iPhone 13", 2); err != nil {
		t.Fatal(err)
	}

	resumen, err := carrito.MostrarCarrito()

	if err != nil {
		t.Fatal(err)
	}

	if len(resumen.Productos) != 1 {
		t.Fatal("El modelo no debe aparecer duplicado")
	}

	if resumen.Productos[0].Cantidad != 3 {
		t.Error("Las cantidades no se acumularon correctamente")
	}
}

// Comprueba el calculo del total de diferentes productos.
func TestCalcularTotal(t *testing.T) {

	inventario := catalogo.NewInventario()
	carrito := NewCarrito(inventario)

	if err := carrito.AgregarAlCarrito("iPhone 13", 2); err != nil {
		t.Fatal(err)
	}

	if err := carrito.AgregarAlCarrito("Redmi Note 14", 1); err != nil {
		t.Fatal(err)
	}

	total, err := carrito.CalcularTotal()

	if err != nil {
		t.Fatal(err)
	}

	if total != 1020 {
		t.Errorf("Se esperaba un total de 1020, se obtuvo %.2f", total)
	}
}

// Comprueba el rechazo de cantidades incorrectas y modelos inexistentes.
func TestProductoInvalido(t *testing.T) {

	inventario := catalogo.NewInventario()
	carrito := NewCarrito(inventario)

	if err := carrito.AgregarAlCarrito("iPhone 13", -2); err == nil {
		t.Error("Se aceptó una cantidad negativa")
	}

	if err := carrito.AgregarAlCarrito("iPhone 13", 0); err == nil {
		t.Error("Se aceptó una cantidad de cero")
	}

	if err := carrito.AgregarAlCarrito("iPhone 99", 1); err == nil {
		t.Error("Se aceptó un celular inexistente")
	}

	resumen, err := carrito.MostrarCarrito()

	if err != nil {
		t.Fatal(err)
	}

	if len(resumen.Productos) != 0 {
		t.Error("El carrito contiene productos inválidos")
	}
}

// Comprueba que no se supere el stock disponible.
func TestStockInsuficiente(t *testing.T) {

	inventario := catalogo.NewInventario()
	carrito := NewCarrito(inventario)

	if err := carrito.AgregarAlCarrito("iPhone 13", 100); err == nil {
		t.Error("Se permitió superar el stock disponible")
	}

	if err := carrito.AgregarAlCarrito("iPhone 13", 3); err != nil {
		t.Fatal(err)
	}

	if err := carrito.AgregarAlCarrito("iPhone 13", 2); err == nil {
		t.Error("Se permitió superar el stock acumulado")
	}

	resumen, err := carrito.MostrarCarrito()

	if err != nil {
		t.Fatal(err)
	}

	if len(resumen.Productos) != 1 || resumen.Productos[0].Cantidad != 3 {
		t.Error("El carrito fue modificado incorrectamente")
	}
}

// Comprueba la compra y la reduccion del stock.
func TestConfirmarCompra(t *testing.T) {

	inventario := catalogo.NewInventario()
	carrito := NewCarrito(inventario)

	if err := carrito.AgregarAlCarrito("iPhone 13", 2); err != nil {
		t.Fatal(err)
	}

	compra, err := carrito.ConfirmarCompra()

	if err != nil {
		t.Fatal(err)
	}

	if compra.Total != 800 {
		t.Error("El importe de la compra es incorrecto")
	}

	celular, err := inventario.BuscarCelular("iPhone 13")

	if err != nil {
		t.Fatal(err)
	}

	if celular.Stock() != 2 {
		t.Error("El stock no se redujo correctamente")
	}

	resumen, err := carrito.MostrarCarrito()

	if err != nil {
		t.Fatal(err)
	}

	if len(resumen.Productos) != 0 || resumen.Total != 0 {
		t.Error("El carrito no se vació después de la compra")
	}
}

// Comprueba que no se pueda confirmar una compra vacia.
func TestCompraVacia(t *testing.T) {

	inventario := catalogo.NewInventario()
	carrito := NewCarrito(inventario)

	if _, err := carrito.ConfirmarCompra(); err == nil {
		t.Error("Se permitió confirmar una compra vacía")
	}
}

// Comprueba que cancelar una seleccion no modifique el stock.
func TestVaciarCarrito(t *testing.T) {

	inventario := catalogo.NewInventario()
	carrito := NewCarrito(inventario)

	if err := carrito.AgregarAlCarrito("iPhone 13", 2); err != nil {
		t.Fatal(err)
	}

	carrito.VaciarCarrito()

	resumen, err := carrito.MostrarCarrito()

	if err != nil {
		t.Fatal(err)
	}

	if len(resumen.Productos) != 0 || resumen.Total != 0 {
		t.Error("El carrito no se vació correctamente")
	}

	celular, err := inventario.BuscarCelular("iPhone 13")

	if err != nil {
		t.Fatal(err)
	}

	if celular.Stock() != 4 {
		t.Error("Cancelar la selección modificó el inventario")
	}
}

// Comprueba que una compra fallida no descuente parcialmente el stock.
func TestCompraFallida(t *testing.T) {

	inventario := catalogo.NewInventario()
	carrito := NewCarrito(inventario)

	if err := carrito.AgregarAlCarrito("iPhone 13", 2); err != nil {
		t.Fatal(err)
	}

	if err := carrito.AgregarAlCarrito("Galaxy S23", 2); err != nil {
		t.Fatal(err)
	}

	// Se simula una modificacion del stock antes de confirmar la compra.
	if err := inventario.ModificarCelular("Galaxy S23", 500, 1); err != nil {
		t.Fatal(err)
	}

	if _, err := carrito.ConfirmarCompra(); err == nil {
		t.Fatal("Se permitió una compra con stock insuficiente")
	}

	iphone, err := inventario.BuscarCelular("iPhone 13")

	if err != nil {
		t.Fatal(err)
	}

	galaxy, err := inventario.BuscarCelular("Galaxy S23")

	if err != nil {
		t.Fatal(err)
	}

	if iphone.Stock() != 4 || galaxy.Stock() != 1 {
		t.Error("La compra fallida modificó el inventario")
	}

	resumen, err := carrito.MostrarCarrito()

	if err != nil {
		t.Fatal(err)
	}

	if len(resumen.Productos) != 2 {
		t.Error("La compra fallida alteró el carrito")
	}
}
