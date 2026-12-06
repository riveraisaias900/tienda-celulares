package ventas

import (
	"errors"
	"fmt"
	"tienda-celulares/catalogo"
)

type Producto struct {
	celular  *catalogo.Celular
	cantidad int
}

type Carrito struct {
	productos []Producto
}

func NewCarrito() *Carrito {
	return &Carrito{}
}

func (c *Carrito) AgregarAlCarrito(modelo string, cantidad int) error {

	celular, err := catalogo.BuscarCelular(modelo)

	if err != nil {
		return err
	}

	if cantidad <= 0 {
		return errors.New("Cantidad incorrecta")
	}

	totalCantidad := cantidad

	for _, producto := range c.productos {
		if producto.celular == celular {
			totalCantidad = totalCantidad + producto.cantidad
		}
	}

	if totalCantidad > celular.GetStock() {
		return errors.New("No hay suficiente stock")
	}

	producto := Producto{
		celular:  celular,
		cantidad: cantidad,
	}

	c.productos = append(c.productos, producto)

	return nil
}

func (c *Carrito) MostrarCarrito() {

	if len(c.productos) == 0 {
		fmt.Println("El carrito esta vacio")
		return
	}

	for _, producto := range c.productos {
		fmt.Println("Modelo:", producto.celular.GetModelo())
		fmt.Println("Cantidad:", producto.cantidad)
		fmt.Printf("Precio: $%.2f\n", producto.celular.GetPrecio())
		fmt.Println("----------------------")
	}
}

func (c *Carrito) CalcularTotal() float64 {

	total := 0.0

	for _, producto := range c.productos {
		total = total + producto.celular.GetPrecio()*float64(producto.cantidad)
	}

	return total
}

func (c *Carrito) ConfirmarCompra() error {

	if len(c.productos) == 0 {
		return errors.New("El carrito esta vacio")
	}

	for _, producto := range c.productos {

		celular, err := catalogo.BuscarCelular(producto.celular.GetModelo())

		if err != nil || celular != producto.celular {
			return errors.New("Un producto ya no esta disponible")
		}

		cantidadTotal := 0

		for _, p := range c.productos {
			if p.celular == celular {
				cantidadTotal = cantidadTotal + p.cantidad
			}
		}

		if cantidadTotal > celular.GetStock() {
			return errors.New("No hay suficiente stock")
		}
	}

	for _, producto := range c.productos {

		nuevoStock := producto.celular.GetStock() - producto.cantidad

		err := producto.celular.SetStock(nuevoStock)

		if err != nil {
			return err
		}
	}

	c.productos = nil

	return nil
}
