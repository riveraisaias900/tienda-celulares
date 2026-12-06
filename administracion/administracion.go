package administracion

import (
	"errors"
	"tienda-celulares/catalogo"
)

func RegistrarCelular(marca string, modelo string, precio float64, stock int) error {

	if marca == "" || modelo == "" {
		return errors.New("Complete los datos del celular")
	}

	if precio <= 0 || stock < 0 {
		return errors.New("Precio o stock incorrecto")
	}

	celular := catalogo.NewCelular(marca, modelo, precio, stock)

	return catalogo.AgregarCelular(celular)
}

func ModificarCelular(modelo string, precio float64, stock int) error {

	celular, err := catalogo.BuscarCelular(modelo)

	if err != nil {
		return err
	}

	if precio <= 0 || stock < 0 {
		return errors.New("Los datos ingresados son incorrectos")
	}

	err = celular.SetPrecio(precio)

	if err != nil {
		return err
	}

	return celular.SetStock(stock)
}

func EliminarCelular(modelo string) error {
	return catalogo.QuitarCelular(modelo)
}
