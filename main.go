package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"tienda-celulares/administracion"
	"tienda-celulares/catalogo"
	"tienda-celulares/recomendaciones"
	"tienda-celulares/ventas"
)

func main() {

	lector := bufio.NewScanner(os.Stdin)
	carrito := ventas.NewCarrito()

	for {

		fmt.Println("\n====================================")
		fmt.Println("SISTEMA DE GESTION DE CELULARES")
		fmt.Println("====================================")
		fmt.Println("1. Mostrar marcas")
		fmt.Println("2. Consultar modelos")
		fmt.Println("3. Ver detalles de un celular")
		fmt.Println("4. Recomendar celulares")
		fmt.Println("5. Registrar celular")
		fmt.Println("6. Modificar celular")
		fmt.Println("7. Eliminar celular")
		fmt.Println("8. Agregar al carrito")
		fmt.Println("9. Consultar carrito y total")
		fmt.Println("10. Confirmar compra")
		fmt.Println("0. Salir")

		fmt.Print("\nSeleccione una opcion: ")

		if !lector.Scan() {
			if lector.Err() != nil {
				fmt.Println("Error al leer los datos:", lector.Err())
			}
			return
		}

		opcion := lector.Text()

		switch opcion {

		case "1":
			fmt.Println(catalogo.MostrarMarcas())

		case "2":
			fmt.Print("Ingrese la marca: ")
			lector.Scan()
			marca := lector.Text()

			fmt.Println(catalogo.ConsultarModelos(marca))

		case "3":
			fmt.Print("Ingrese el modelo: ")
			lector.Scan()
			modelo := lector.Text()

			fmt.Println(catalogo.VerDetalles(modelo))

		case "4":
			fmt.Println("Tipos de uso:")
			fmt.Println("trabajo, estudio, entretenimiento")

			fmt.Print("Ingrese el tipo de uso: ")
			lector.Scan()
			uso := strings.ToLower(lector.Text())

			resultado, err := recomendaciones.RecomendarCelulares(uso)

			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Println(resultado)
			}

		case "5":
			fmt.Print("Ingrese la marca: ")
			lector.Scan()
			marca := lector.Text()

			fmt.Print("Ingrese el modelo: ")
			lector.Scan()
			modelo := lector.Text()

			fmt.Print("Ingrese el precio: ")
			lector.Scan()
			precio, err1 := strconv.ParseFloat(lector.Text(), 64)

			fmt.Print("Ingrese el stock: ")
			lector.Scan()
			stock, err2 := strconv.Atoi(lector.Text())

			if err1 != nil || err2 != nil {
				fmt.Println("Los datos ingresados no son validos")
				continue
			}

			err := administracion.RegistrarCelular(marca, modelo, precio, stock)

			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Celular registrado correctamente")
			}

		case "6":
			fmt.Print("Ingrese el modelo: ")
			lector.Scan()
			modelo := lector.Text()

			fmt.Print("Ingrese el nuevo precio: ")
			lector.Scan()
			precio, err1 := strconv.ParseFloat(lector.Text(), 64)

			fmt.Print("Ingrese el nuevo stock: ")
			lector.Scan()
			stock, err2 := strconv.Atoi(lector.Text())

			if err1 != nil || err2 != nil {
				fmt.Println("Los datos ingresados no son validos")
				continue
			}

			err := administracion.ModificarCelular(modelo, precio, stock)

			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Celular modificado correctamente")
			}

		case "7":
			fmt.Print("Ingrese el modelo que desea eliminar: ")
			lector.Scan()
			modelo := lector.Text()

			err := administracion.EliminarCelular(modelo)

			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Celular eliminado correctamente")
			}

		case "8":
			fmt.Print("Ingrese el modelo: ")
			lector.Scan()
			modelo := lector.Text()

			fmt.Print("Ingrese la cantidad: ")
			lector.Scan()
			cantidad, err := strconv.Atoi(lector.Text())

			if err != nil {
				fmt.Println("Cantidad no valida")
				continue
			}

			err = carrito.AgregarAlCarrito(modelo, cantidad)

			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Celular agregado al carrito")
			}

		case "9":
			carrito.MostrarCarrito()
			fmt.Printf("Total a pagar: $%.2f\n", carrito.CalcularTotal())

		case "10":
			total := carrito.CalcularTotal()

			err := carrito.ConfirmarCompra()

			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Compra realizada correctamente")
				fmt.Printf("Total pagado: $%.2f\n", total)
			}

		case "0":
			fmt.Println("Gracias por utilizar el sistema")
			return

		default:
			fmt.Println("Opcion no valida")
		}
	}
}
