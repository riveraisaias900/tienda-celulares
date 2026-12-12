package catalogo

import (
	"errors"
	"math"
	"sort"
	"strings"
	"sync"
)

// Celular representa los dispositivos que son registrados al inventario.
// Sus atributos son privados para mantener la encapsulación.
type Celular struct {
	marca  string
	modelo string
	precio float64
	stock  int
}

// NewCelular construye un nuevo dispositivo.
func NewCelular(marca string, modelo string, precio float64, stock int) *Celular {
	return &Celular{
		marca:  marca,
		modelo: modelo,
		precio: precio,
		stock:  stock,
	}
}

// Métodos de consulta de los atributos del celular.

func (c *Celular) Marca() string {
	return c.marca
}

func (c *Celular) Modelo() string {
	return c.modelo
}

func (c *Celular) Precio() float64 {
	return c.precio
}

func (c *Celular) Stock() int {
	return c.stock
}

// SetPrecio hace una modificacion del precio despues de validar su valor.
func (c *Celular) SetPrecio(precio float64) error {
	if precio <= 0 || math.IsNaN(precio) || math.IsInf(precio, 0) {
		return errors.New("precio no válido")
	}

	c.precio = precio
	return nil
}

// SetStock impide registrar cantidades negativas.
func (c *Celular) SetStock(stock int) error {
	if stock < 0 {
		return errors.New("stock no válido")
	}

	c.stock = stock
	return nil
}

// Inventario almacena los celulares del sistema.
// El mutex protege los datos frente a solicitudes simultáneas.
type Inventario struct {
	celulares map[string]Celular
	mu        sync.RWMutex
}

// NewInventario inicializa el inventario con los celulares disponibles.
func NewInventario() *Inventario {
	return &Inventario{
		celulares: map[string]Celular{
			"iPhone 11":     *NewCelular("Apple", "iPhone 11", 250, 5),
			"iPhone 13":     *NewCelular("Apple", "iPhone 13", 400, 4),
			"Galaxy A36":    *NewCelular("Samsung", "Galaxy A36", 300, 6),
			"Galaxy S23":    *NewCelular("Samsung", "Galaxy S23", 500, 3),
			"Redmi 13":      *NewCelular("Xiaomi", "Redmi 13", 150, 8),
			"Redmi Note 14": *NewCelular("Xiaomi", "Redmi Note 14", 220, 5),
		},
	}
}

// MostrarMarcas obtiene las marcas disponibles sin duplicados.
func (i *Inventario) MostrarMarcas() []string {
	i.mu.RLock()
	defer i.mu.RUnlock()

	marcas := make([]string, 0)
	registradas := make(map[string]bool)

	for _, celular := range i.celulares {
		if !registradas[celular.marca] {
			marcas = append(marcas, celular.marca)
			registradas[celular.marca] = true
		}
	}

	sort.Strings(marcas)

	return marcas
}

// ConsultarModelos devuelve los modelos de una marca.
func (i *Inventario) ConsultarModelos(marca string) []string {
	i.mu.RLock()
	defer i.mu.RUnlock()

	modelos := make([]string, 0)

	for _, celular := range i.celulares {
		if celular.marca == marca {
			modelos = append(modelos, celular.modelo)
		}
	}

	sort.Strings(modelos)

	return modelos
}

// BuscarCelular devuelve una copia del dispositivo encontrado.
// Esto evita modificar directamente los datos del inventario.
func (i *Inventario) BuscarCelular(modelo string) (*Celular, error) {
	i.mu.RLock()
	defer i.mu.RUnlock()

	celular, existe := i.celulares[modelo]

	if !existe {
		return nil, errors.New("celular no encontrado")
	}

	return &celular, nil
}

// VerDetalles permite consultar la información de un celular.
func (i *Inventario) VerDetalles(modelo string) (*Celular, error) {
	return i.BuscarCelular(modelo)
}

// AgregarCelular registra un dispositivo después de validar sus datos.
func (i *Inventario) AgregarCelular(celular *Celular) error {
	if celular == nil {
		return errors.New("celular no válido")
	}

	if strings.TrimSpace(celular.marca) == "" ||
		strings.TrimSpace(celular.modelo) == "" {
		return errors.New("la marca y el modelo son obligatorios")
	}

	if celular.precio <= 0 || math.IsNaN(celular.precio) ||
		math.IsInf(celular.precio, 0) {
		return errors.New("precio no válido")
	}

	if celular.stock < 0 {
		return errors.New("stock no válido")
	}

	i.mu.Lock()
	defer i.mu.Unlock()

	if _, existe := i.celulares[celular.modelo]; existe {
		return errors.New("el celular ya existe")
	}

	i.celulares[celular.modelo] = *celular

	return nil
}

// ModificarCelular actualiza el precio y stock de un dispositivo.
func (i *Inventario) ModificarCelular(modelo string, precio float64, stock int) error {
	i.mu.Lock()
	defer i.mu.Unlock()

	celular, existe := i.celulares[modelo]

	if !existe {
		return errors.New("celular no encontrado")
	}

	if err := celular.SetPrecio(precio); err != nil {
		return err
	}

	if err := celular.SetStock(stock); err != nil {
		return err
	}

	i.celulares[modelo] = celular

	return nil
}

// QuitarCelular elimina un dispositivo del inventario.
func (i *Inventario) QuitarCelular(modelo string) error {
	i.mu.Lock()
	defer i.mu.Unlock()

	if _, existe := i.celulares[modelo]; !existe {
		return errors.New("celular no encontrado")
	}

	delete(i.celulares, modelo)

	return nil
}

// ConsultarCelulares obtiene una copia de varios dispositivos
// manteniendo protegido el inventario durante toda la consulta.
func (i *Inventario) ConsultarCelulares(modelos []string) (map[string]Celular, error) {
	i.mu.RLock()
	defer i.mu.RUnlock()

	resultado := make(map[string]Celular)

	for _, modelo := range modelos {
		celular, existe := i.celulares[modelo]

		if !existe {
			return nil, errors.New("celular no encontrado: " + modelo)
		}

		resultado[modelo] = celular
	}

	return resultado, nil
}

// DescontarStock verifica y actualiza las existencias de una compra.
// Si algún producto no está disponible, no se modifica el inventario.
func (i *Inventario) DescontarStock(cantidades map[string]int) (map[string]Celular, error) {
	i.mu.Lock()
	defer i.mu.Unlock()

	if len(cantidades) == 0 {
		return nil, errors.New("la compra está vacía")
	}

	comprados := make(map[string]Celular)

	// Primero se validan todos los productos de la compra.
	for modelo, cantidad := range cantidades {

		celular, existe := i.celulares[modelo]

		if !existe {
			return nil, errors.New("celular no disponible: " + modelo)
		}

		if cantidad <= 0 {
			return nil, errors.New("cantidad incorrecta")
		}

		if cantidad > celular.stock {
			return nil, errors.New("no hay suficiente stock de " + modelo)
		}

		comprados[modelo] = celular
	}

	// Solo después de validar todos los productos se descuenta el stock.
	for modelo, cantidad := range cantidades {

		celular := i.celulares[modelo]
		celular.stock = celular.stock - cantidad
		i.celulares[modelo] = celular
	}

	return comprados, nil
}
