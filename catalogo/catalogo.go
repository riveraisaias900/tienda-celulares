package catalogo

import (
	"errors"
	"fmt"
)

type Celular struct {
	marca  string
	modelo string
	precio float64
	stock  int
}

// Constructor de celulares
func NewCelular(marca string, modelo string, precio float64, stock int) *Celular {
	return &Celular{
		marca:  marca,
		modelo: modelo,
		precio: precio,
		stock:  stock,
	}
}

func (c *Celular) GetMarca() string {
	return c.marca
}

func (c *Celular) GetModelo() string {
	return c.modelo
}

func (c *Celular) GetPrecio() float64 {
	return c.precio
}

func (c *Celular) GetStock() int {
	return c.stock
}

func (c *Celular) SetPrecio(precio float64) error {
	if precio <= 0 {
		return errors.New("Precio no valido")
	}

	c.precio = precio
	return nil
}

func (c *Celular) SetStock(stock int) error {
	if stock < 0 {
		return errors.New("Stock no valido")
	}

	c.stock = stock
	return nil
}

// Inventario inicial de celulares
var inventario = map[string]*Celular{
	"iPhone 11":     NewCelular("Apple", "iPhone 11", 250, 5),
	"iPhone 13":     NewCelular("Apple", "iPhone 13", 400, 4),
	"Galaxy A36":    NewCelular("Samsung", "Galaxy A36", 300, 6),
	"Galaxy S23":    NewCelular("Samsung", "Galaxy S23", 500, 3),
	"Redmi 13":      NewCelular("Xiaomi", "Redmi 13", 150, 8),
	"Redmi Note 14": NewCelular("Xiaomi", "Redmi Note 14", 220, 5),
}

func MostrarMarcas() string {
	return "Apple, Samsung, Xiaomi"
}

func ConsultarModelos(marca string) string {
	resultado := ""

	for _, celular := range inventario {
		if celular.marca == marca {
			resultado = resultado + celular.modelo + "\n"
		}
	}

	if resultado == "" {
		return "No pudimos encontrar modelos"
	}

	return resultado
}

func VerDetalles(modelo string) string {
	celular, existe := inventario[modelo]

	if !existe {
		return "El celular no pudo ser encontrado"
	}

	return fmt.Sprintf("Marca: %s\nModelo: %s\nPrecio: $%.2f\nStock: %d",
		celular.marca, celular.modelo, celular.precio, celular.stock)
}

func BuscarCelular(modelo string) (*Celular, error) {
	celular, existe := inventario[modelo]

	if !existe {
		return nil, errors.New("Celular no encontrado")
	}

	return celular, nil
}

func AgregarCelular(celular *Celular) error {
	if _, existe := inventario[celular.modelo]; existe {
		return errors.New("El celular ya existe")
	}

	inventario[celular.modelo] = celular
	return nil
}

func QuitarCelular(modelo string) error {
	if _, existe := inventario[modelo]; !existe {
		return errors.New("Celular no encontrado")
	}

	delete(inventario, modelo)
	return nil
}
