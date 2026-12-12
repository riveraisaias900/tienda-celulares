package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"tienda-celulares/administracion"
	"tienda-celulares/catalogo"
	"tienda-celulares/recomendaciones"
	"tienda-celulares/ventas"
)

// Datos utilizados para registrar un celular mediante JSON.
type SolicitudCelular struct {
	Marca  string   `json:"marca"`
	Modelo string   `json:"modelo"`
	Precio *float64 `json:"precio"`
	Stock  *int     `json:"stock"`
}

// Datos utilizados para modificar un celular.
type SolicitudModificacion struct {
	Precio *float64 `json:"precio"`
	Stock  *int     `json:"stock"`
}

// Datos necesarios para agregar un producto al carrito.
type SolicitudCarrito struct {
	Modelo   string `json:"modelo"`
	Cantidad int    `json:"cantidad"`
}

// Representacion publica de un celular para las respuestas JSON.
type RespuestaCelular struct {
	Marca  string  `json:"marca"`
	Modelo string  `json:"modelo"`
	Precio float64 `json:"precio"`
	Stock  int     `json:"stock"`
}

// responderJSON convierte los datos en una respuesta HTTP con JSON.
func responderJSON(w http.ResponseWriter, estado int, datos any) {

	contenido, err := json.Marshal(datos)

	if err != nil {
		estado = http.StatusInternalServerError
		contenido = []byte(`{"error":"error al generar JSON"}`)
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(estado)
	w.Write(contenido)
}

// responderError envia un mensaje de error en formato JSON.
func responderError(w http.ResponseWriter, estado int, mensaje string) {
	responderJSON(w, estado, map[string]string{
		"error": mensaje,
	})
}

// responderErrorNegocio relaciona los errores del sistema
// con los codigos de estado HTTP correspondientes.
func responderErrorNegocio(w http.ResponseWriter, err error) {

	mensaje := err.Error()
	estado := http.StatusBadRequest

	switch {
	case strings.HasPrefix(mensaje, "celular no encontrado"):
		estado = http.StatusNotFound

	case strings.HasPrefix(mensaje, "celular no disponible"),
		strings.HasPrefix(mensaje, "no hay suficiente stock"),
		mensaje == "el celular ya existe",
		mensaje == "el carrito está vacío":
		estado = http.StatusConflict
	}

	responderError(w, estado, mensaje)
}

// leerJSON recibe y valida los datos enviados por el cliente.
func leerJSON(w http.ResponseWriter, r *http.Request, destino any) bool {

	// Limita el tamaño de los datos recibidos.
	r.Body = http.MaxBytesReader(w, r.Body, 1024*1024)

	decodificador := json.NewDecoder(r.Body)
	decodificador.DisallowUnknownFields()

	if err := decodificador.Decode(destino); err != nil {
		responderError(w, http.StatusBadRequest, "datos JSON no válidos")
		return false
	}

	// Impide recibir mas de un objeto JSON en una solicitud.
	if decodificador.Decode(new(any)) != io.EOF {
		responderError(w, http.StatusBadRequest, "contenido JSON adicional no válido")
		return false
	}

	return true
}

// metodoNoPermitido informa cuando se utiliza un metodo HTTP incorrecto.
func metodoNoPermitido(w http.ResponseWriter, permitidos string) {
	w.Header().Set("Allow", permitidos)

	responderError(w, http.StatusMethodNotAllowed,
		"método HTTP no permitido")
}

// nuevoServidor conecta los modulos y define los servicios web.
// Se encuentra separado de main para facilitar las pruebas HTTP.
func nuevoServidor() http.Handler {

	inventario := catalogo.NewInventario()
	admin := administracion.NewAdministracion(inventario)
	carrito := ventas.NewCarrito(inventario)

	mux := http.NewServeMux()

	// SERVICIO 1: Mostrar marcas.
	mux.HandleFunc("/marcas", func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodGet {
			metodoNoPermitido(w, "GET")
			return
		}

		responderJSON(w, http.StatusOK, map[string]any{
			"marcas": inventario.MostrarMarcas(),
		})
	})

	// SERVICIOS 2 y 5: Consultar modelos y registrar celulares.
	mux.HandleFunc("/celulares", func(w http.ResponseWriter, r *http.Request) {

		switch r.Method {

		case http.MethodGet:

			marca := strings.TrimSpace(r.URL.Query().Get("marca"))

			if marca == "" {
				responderError(w, http.StatusBadRequest, "debe indicar una marca")
				return
			}

			responderJSON(w, http.StatusOK, map[string]any{
				"marca":   marca,
				"modelos": inventario.ConsultarModelos(marca),
			})

		case http.MethodPost:

			var solicitud SolicitudCelular

			if !leerJSON(w, r, &solicitud) {
				return
			}

			if solicitud.Precio == nil || solicitud.Stock == nil {
				responderError(w, http.StatusBadRequest, "el precio y el stock son obligatorios")
				return
			}

			err := admin.RegistrarCelular(
				strings.TrimSpace(solicitud.Marca),
				strings.TrimSpace(solicitud.Modelo),
				*solicitud.Precio,
				*solicitud.Stock,
			)

			if err != nil {
				responderErrorNegocio(w, err)
				return
			}

			responderJSON(w, http.StatusCreated, map[string]string{
				"mensaje": "celular registrado correctamente",
			})

		default:
			metodoNoPermitido(w, "GET, POST")
		}
	})

	// SERVICIOS 3, 6 y 7: Consultar, modificar y eliminar un celular.
	mux.HandleFunc("/celulares/{modelo}", func(w http.ResponseWriter, r *http.Request) {

		modelo := r.PathValue("modelo")

		switch r.Method {

		case http.MethodGet:

			celular, err := inventario.VerDetalles(modelo)

			if err != nil {
				responderErrorNegocio(w, err)
				return
			}

			respuesta := RespuestaCelular{
				Marca:  celular.Marca(),
				Modelo: celular.Modelo(),
				Precio: celular.Precio(),
				Stock:  celular.Stock(),
			}

			responderJSON(w, http.StatusOK, respuesta)

		case http.MethodPut:

			var solicitud SolicitudModificacion

			if !leerJSON(w, r, &solicitud) {
				return
			}

			if solicitud.Precio == nil || solicitud.Stock == nil {
				responderError(w, http.StatusBadRequest, "el precio y el stock son obligatorios")
				return
			}

			err := admin.ModificarCelular(
				modelo,
				*solicitud.Precio,
				*solicitud.Stock,
			)

			if err != nil {
				responderErrorNegocio(w, err)
				return
			}

			responderJSON(w, http.StatusOK, map[string]string{
				"mensaje": "celular modificado correctamente",
			})

		case http.MethodDelete:

			err := admin.EliminarCelular(modelo)

			if err != nil {
				responderErrorNegocio(w, err)
				return
			}

			responderJSON(w, http.StatusOK, map[string]string{
				"mensaje": "celular eliminado correctamente",
			})

		default:
			metodoNoPermitido(w, "GET, PUT, DELETE")
		}
	})

	// SERVICIO 4: Recomendar celulares segun su uso.
	mux.HandleFunc("/recomendaciones", func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodGet {
			metodoNoPermitido(w, "GET")
			return
		}

		uso := r.URL.Query().Get("uso")

		resultado, err := recomendaciones.RecomendarCelulares(inventario, uso)

		if err != nil {
			responderErrorNegocio(w, err)
			return
		}

		responderJSON(w, http.StatusOK, resultado)
	})

	// SERVICIOS 8, 9 y 11: Agregar, consultar y vaciar el carrito.
	mux.HandleFunc("/carrito", func(w http.ResponseWriter, r *http.Request) {

		switch r.Method {

		case http.MethodPost:

			var solicitud SolicitudCarrito

			if !leerJSON(w, r, &solicitud) {
				return
			}

			err := carrito.AgregarAlCarrito(
				strings.TrimSpace(solicitud.Modelo),
				solicitud.Cantidad,
			)

			if err != nil {
				responderErrorNegocio(w, err)
				return
			}

			responderJSON(w, http.StatusOK, map[string]string{
				"mensaje": "celular agregado al carrito",
			})

		case http.MethodGet:

			resumen, err := carrito.MostrarCarrito()

			if err != nil {
				responderErrorNegocio(w, err)
				return
			}

			responderJSON(w, http.StatusOK, resumen)

		case http.MethodDelete:

			carrito.VaciarCarrito()

			responderJSON(w, http.StatusOK, map[string]string{
				"mensaje": "carrito vaciado correctamente",
			})

		default:
			metodoNoPermitido(w, "GET, POST, DELETE")
		}
	})

	// SERVICIO 10: Confirmar compra y actualizar el inventario.
	mux.HandleFunc("/compra", func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodPost {
			metodoNoPermitido(w, "POST")
			return
		}

		resumen, err := carrito.ConfirmarCompra()

		if err != nil {
			responderErrorNegocio(w, err)
			return
		}

		responderJSON(w, http.StatusOK, map[string]any{
			"mensaje": "compra realizada correctamente",
			"compra":  resumen,
		})
	})

	// Respuesta para las rutas que no existen.
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		responderError(w, http.StatusNotFound, "servicio no encontrado")
	})

	return mux
}

// main inicia el servidor HTTP del sistema.
func main() {

	servidor := &http.Server{
		Addr:              "127.0.0.1:8080",
		Handler:           nuevoServidor(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Println("========================================")
	log.Println("SISTEMA DE GESTION DE VENTA DE CELULARES")
	log.Println("Servidor iniciado en http://localhost:8080")
	log.Println("========================================")

	log.Fatal(servidor.ListenAndServe())
}
