package administracion

import (
	"tienda-celulares/catalogo"
)

// Administracion gestiona las operaciones administrativas
// sobre el inventario de celulares.
type Administracion struct {
	inventario *catalogo.Inventario
}

// NewAdministracion recibe el inventario que utilizará el módulo.
func NewAdministracion(inventario *catalogo.Inventario) *Administracion {
	return &Administracion{
		inventario: inventario,
	}
}

// RegistrarCelular crea y registra un dispositivo en el inventario.
func (a *Administracion) RegistrarCelular(marca string, modelo string, precio float64, stock int) error {
	celular := catalogo.NewCelular(marca, modelo, precio, stock)

	return a.inventario.AgregarCelular(celular)
}

// ModificarCelular actualiza el precio y stock de un dispositivo.
func (a *Administracion) ModificarCelular(modelo string, precio float64, stock int) error {
	return a.inventario.ModificarCelular(modelo, precio, stock)
}

// EliminarCelular retira un dispositivo del inventario.
func (a *Administracion) EliminarCelular(modelo string) error {
	return a.inventario.QuitarCelular(modelo)
}
