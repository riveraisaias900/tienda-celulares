package ventas

import (
	"errors"
	"sync"
	"tienda-celulares/catalogo"
)

// Producto representa un dispositivo agregado al carrito.
type Producto struct {
	modelo   string
	cantidad int
}

// DetalleProducto representa la información de un producto en JSON.
type DetalleProducto struct {
	Marca    string  `json:"marca"`
	Modelo   string  `json:"modelo"`
	Cantidad int     `json:"cantidad"`
	Precio   float64 `json:"precio"`
	Subtotal float64 `json:"subtotal"`
}

// ResumenCarrito contiene los productos y el total de la compra.
type ResumenCarrito struct {
	Productos []DetalleProducto `json:"productos"`
	Total     float64           `json:"total"`
}

// Carrito almacena los productos seleccionados por el usuario.
// El mutex protege su contenido frente a solicitudes simultáneas.
type Carrito struct {
	productos  []Producto
	inventario *catalogo.Inventario
	mu         sync.Mutex
}

// NewCarrito crea un carrito asociado al inventario del sistema.
func NewCarrito(inventario *catalogo.Inventario) *Carrito {
	return &Carrito{
		productos:  make([]Producto, 0),
		inventario: inventario,
	}
}

// AgregarAlCarrito incorpora un producto después de verificar el stock.
func (c *Carrito) AgregarAlCarrito(modelo string, cantidad int) error {

	if cantidad <= 0 {
		return errors.New("cantidad incorrecta")
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	celular, err := c.inventario.BuscarCelular(modelo)

	if err != nil {
		return err
	}

	// Si el modelo ya existe en el carrito, se acumula su cantidad.
	for indice, producto := range c.productos {

		if producto.modelo == modelo {

			if cantidad > celular.Stock()-producto.cantidad {
				return errors.New("no hay suficiente stock")
			}

			c.productos[indice].cantidad += cantidad

			return nil
		}
	}

	if cantidad > celular.Stock() {
		return errors.New("no hay suficiente stock")
	}

	producto := Producto{
		modelo:   modelo,
		cantidad: cantidad,
	}

	c.productos = append(c.productos, producto)

	return nil
}

// crearResumen construye los detalles y calcula el total de los productos.
func crearResumen(productos []Producto, celulares map[string]catalogo.Celular) ResumenCarrito {

	resumen := ResumenCarrito{
		Productos: make([]DetalleProducto, 0),
		Total:     0,
	}

	for _, producto := range productos {

		celular := celulares[producto.modelo]

		subtotal := celular.Precio() * float64(producto.cantidad)

		detalle := DetalleProducto{
			Marca:    celular.Marca(),
			Modelo:   celular.Modelo(),
			Cantidad: producto.cantidad,
			Precio:   celular.Precio(),
			Subtotal: subtotal,
		}

		resumen.Productos = append(resumen.Productos, detalle)
		resumen.Total += subtotal
	}

	return resumen
}

// MostrarCarrito devuelve los productos y sus precios actuales.
func (c *Carrito) MostrarCarrito() (ResumenCarrito, error) {

	c.mu.Lock()
	defer c.mu.Unlock()

	modelos := make([]string, 0)

	for _, producto := range c.productos {
		modelos = append(modelos, producto.modelo)
	}

	celulares, err := c.inventario.ConsultarCelulares(modelos)

	if err != nil {
		return ResumenCarrito{}, err
	}

	return crearResumen(c.productos, celulares), nil
}

// CalcularTotal devuelve el importe total del carrito.
func (c *Carrito) CalcularTotal() (float64, error) {

	resumen, err := c.MostrarCarrito()

	if err != nil {
		return 0, err
	}

	return resumen.Total, nil
}

// ConfirmarCompra verifica y descuenta el stock de forma atómica.
// El carrito solamente se vacía cuando la compra es exitosa.
func (c *Carrito) ConfirmarCompra() (ResumenCarrito, error) {

	c.mu.Lock()
	defer c.mu.Unlock()

	if len(c.productos) == 0 {
		return ResumenCarrito{}, errors.New("el carrito está vacío")
	}

	cantidades := make(map[string]int)

	for _, producto := range c.productos {
		cantidades[producto.modelo] = producto.cantidad
	}

	celulares, err := c.inventario.DescontarStock(cantidades)

	if err != nil {
		return ResumenCarrito{}, err
	}

	resumen := crearResumen(c.productos, celulares)

	c.productos = make([]Producto, 0)

	return resumen, nil
}

// VaciarCarrito permite cancelar la selección de productos.
func (c *Carrito) VaciarCarrito() {

	c.mu.Lock()
	defer c.mu.Unlock()

	c.productos = make([]Producto, 0)
}
