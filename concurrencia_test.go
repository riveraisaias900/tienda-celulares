package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"tienda-celulares/catalogo"
	"tienda-celulares/ventas"
)

// Comprueba que dos carritos no puedan vender
// mas unidades de las disponibles en el inventario.
func TestComprasSimultaneas(t *testing.T) {

	inventario := catalogo.NewInventario()

	carrito1 := ventas.NewCarrito(inventario)
	carrito2 := ventas.NewCarrito(inventario)

	if err := carrito1.AgregarAlCarrito("iPhone 13", 3); err != nil {
		t.Fatal(err)
	}

	if err := carrito2.AgregarAlCarrito("iPhone 13", 3); err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup

	resultados := make(chan error, 2)
	inicio := make(chan struct{})

	for _, carrito := range []*ventas.Carrito{carrito1, carrito2} {

		wg.Add(1)

		go func(c *ventas.Carrito) {

			defer wg.Done()

			<-inicio

			_, err := c.ConfirmarCompra()

			resultados <- err

		}(carrito)
	}

	close(inicio)

	wg.Wait()
	close(resultados)

	exitosas := 0
	rechazadas := 0

	for err := range resultados {

		if err == nil {
			exitosas++
		} else {
			rechazadas++
		}
	}

	celular, err := inventario.BuscarCelular("iPhone 13")

	if err != nil {
		t.Fatal(err)
	}

	t.Logf("Compras exitosas: %d", exitosas)
	t.Logf("Compras rechazadas: %d", rechazadas)
	t.Logf("Stock final: %d", celular.Stock())

	if exitosas != 1 || rechazadas != 1 {
		t.Error("Se esperaba una compra exitosa y una rechazada")
	}

	if celular.Stock() != 1 {
		t.Error("El stock final no es correcto")
	}
}

// Comprueba el funcionamiento del servidor ante
// multiples solicitudes HTTP simultaneas.
func TestSolicitudesSimultaneasHTTP(t *testing.T) {

	servidor := httptest.NewServer(nuevoServidor())
	defer servidor.Close()

	cliente := servidor.Client()

	var wg sync.WaitGroup

	totalSolicitudes := 40

	resultados := make(chan bool, totalSolicitudes)
	inicio := make(chan struct{})

	for i := 0; i < totalSolicitudes; i++ {

		wg.Add(1)

		go func(numero int) {

			defer wg.Done()

			<-inicio

			metodo := http.MethodGet
			ruta := "/celulares/iPhone%2013"
			cuerpo := ""

			// La mitad consulta y la otra mitad modifica.
			if numero%2 == 0 {

				metodo = http.MethodPut
				cuerpo = `{"precio":350,"stock":8}`
			}

			solicitud, err := http.NewRequest(
				metodo,
				servidor.URL+ruta,
				strings.NewReader(cuerpo),
			)

			if err != nil {
				resultados <- false
				return
			}

			solicitud.Header.Set("Content-Type", "application/json")

			respuesta, err := cliente.Do(solicitud)

			if err != nil {
				resultados <- false
				return
			}

			defer respuesta.Body.Close()

			var datos map[string]any

			err = json.NewDecoder(respuesta.Body).Decode(&datos)

			if err != nil || respuesta.StatusCode != http.StatusOK {
				resultados <- false
				return
			}

			if metodo == http.MethodGet {

				inicial := datos["precio"] == float64(400) &&
					datos["stock"] == float64(4)

				actualizado := datos["precio"] == float64(350) &&
					datos["stock"] == float64(8)

				resultados <- inicial || actualizado

			} else {

				resultados <- datos["mensaje"] ==
					"celular modificado correctamente"
			}

		}(i)
	}

	close(inicio)

	wg.Wait()
	close(resultados)

	exitosas := 0
	fallidas := 0

	for resultado := range resultados {

		if resultado {
			exitosas++
		} else {
			fallidas++
		}
	}

	t.Logf("Solicitudes realizadas: %d", totalSolicitudes)
	t.Logf("Solicitudes exitosas: %d", exitosas)
	t.Logf("Solicitudes fallidas: %d", fallidas)

	if exitosas != totalSolicitudes {
		t.Error("No todas las solicitudes fueron exitosas")
	}

	// Comprueba el estado final del inventario.
	respuesta, err := cliente.Get(
		servidor.URL + "/celulares/iPhone%2013",
	)

	if err != nil {
		t.Fatal(err)
	}

	defer respuesta.Body.Close()

	var celular RespuestaCelular

	if err := json.NewDecoder(respuesta.Body).Decode(&celular); err != nil {
		t.Fatal(err)
	}

	if respuesta.StatusCode != http.StatusOK ||
		celular.Precio != 350 || celular.Stock != 8 {
		t.Error("El inventario final no es correcto")
	}

	t.Logf("Precio final: %.2f", celular.Precio)
	t.Logf("Stock final: %d", celular.Stock)
}

// Comprueba que una compra no se confirme dos veces
// cuando llegan varias solicitudes simultaneas.
func TestConfirmacionesSimultaneasHTTP(t *testing.T) {

	servidor := nuevoServidor()

	solicitudHTTP(t, servidor, "POST", "/carrito",
		`{"modelo":"iPhone 13","cantidad":2}`,
		200, `{"mensaje":"celular agregado al carrito"}`)

	var wg sync.WaitGroup

	resultados := make(chan int, 10)
	inicio := make(chan struct{})

	for i := 0; i < 10; i++ {

		wg.Add(1)

		go func() {

			defer wg.Done()

			<-inicio

			solicitud := httptest.NewRequest(
				http.MethodPost,
				"/compra",
				nil,
			)

			respuesta := httptest.NewRecorder()

			servidor.ServeHTTP(respuesta, solicitud)

			resultados <- respuesta.Code

		}()
	}

	close(inicio)

	wg.Wait()
	close(resultados)

	exitosas := 0
	rechazadas := 0

	for estado := range resultados {

		switch estado {

		case http.StatusOK:
			exitosas++

		case http.StatusConflict:
			rechazadas++

		default:
			t.Errorf("Codigo HTTP inesperado: %d", estado)
		}
	}

	t.Logf("Confirmaciones recibidas: 10")
	t.Logf("Compras confirmadas: %d", exitosas)
	t.Logf("Confirmaciones rechazadas: %d", rechazadas)

	if exitosas != 1 || rechazadas != 9 {
		t.Error("La compra debe confirmarse una sola vez")
	}

	// Comprueba que solo se descontaron dos unidades.
	solicitudHTTP(t, servidor, "GET", "/celulares/iPhone%2013", "", 200,
		`{"marca":"Apple","modelo":"iPhone 13","precio":400,"stock":2}`)

	solicitudHTTP(t, servidor, "GET", "/carrito", "", 200,
		`{"productos":[],"total":0}`)
}
