package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

// solicitudHTTP simula una solicitud y comprueba
// el codigo de estado y el contenido JSON de la respuesta.
func solicitudHTTP(t *testing.T, servidor http.Handler, metodo string, ruta string, cuerpo string, estado int, esperado string) {

	t.Helper()

	solicitud := httptest.NewRequest(metodo, ruta, strings.NewReader(cuerpo))

	solicitud.Header.Set("Content-Type", "application/json")

	respuesta := httptest.NewRecorder()

	servidor.ServeHTTP(respuesta, solicitud)

	if respuesta.Code != estado {
		t.Fatalf("%s %s: se esperaba %d, se obtuvo %d. Respuesta: %s",
			metodo, ruta, estado, respuesta.Code, respuesta.Body.String())
	}

	if !strings.HasPrefix(respuesta.Header().Get("Content-Type"), "application/json") {
		t.Fatal("La respuesta no tiene formato JSON")
	}

	var obtenido any
	var esperadoJSON any

	if err := json.Unmarshal(respuesta.Body.Bytes(), &obtenido); err != nil {
		t.Fatal(err)
	}

	if err := json.Unmarshal([]byte(esperado), &esperadoJSON); err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(obtenido, esperadoJSON) {
		t.Errorf("%s %s: respuesta inesperada: %s",
			metodo, ruta, respuesta.Body.String())
	}
}

// Comprueba los servicios de consulta del catalogo.
func TestConsultasHTTP(t *testing.T) {

	servidor := nuevoServidor()

	solicitudHTTP(t, servidor, "GET", "/marcas", "", 200,
		`{"marcas":["Apple","Samsung","Xiaomi"]}`)

	solicitudHTTP(t, servidor, "GET", "/celulares?marca=Apple", "", 200,
		`{"marca":"Apple","modelos":["iPhone 11","iPhone 13"]}`)

	solicitudHTTP(t, servidor, "GET", "/celulares/iPhone%2013", "", 200,
		`{"marca":"Apple","modelo":"iPhone 13","precio":400,"stock":4}`)
}

// Comprueba el servicio web de recomendaciones.
func TestRecomendacionesHTTP(t *testing.T) {

	servidor := nuevoServidor()

	solicitudHTTP(t, servidor, "GET", "/recomendaciones?uso=trabajo", "", 200,
		`{"uso":"trabajo","mensaje":"Para trabajo se sugiere el siguiente dispositivo","marca":"Apple","modelo":"iPhone 13","precio":400,"stock":4}`)

	solicitudHTTP(t, servidor, "GET", "/recomendaciones?uso=estudio", "", 200,
		`{"uso":"estudio","mensaje":"Para estudio se sugiere el siguiente dispositivo","marca":"Xiaomi","modelo":"Redmi Note 14","precio":220,"stock":5}`)

	solicitudHTTP(t, servidor, "GET", "/recomendaciones?uso=entretenimiento", "", 200,
		`{"uso":"entretenimiento","mensaje":"Para entretenimiento se sugiere el siguiente dispositivo","marca":"Samsung","modelo":"Galaxy S23","precio":500,"stock":3}`)
}

// Comprueba el registro, consulta, modificacion y eliminacion.
func TestAdministracionHTTP(t *testing.T) {

	servidor := nuevoServidor()

	solicitudHTTP(t, servidor, "POST", "/celulares",
		`{"marca":"Apple","modelo":"iPhone 14","precio":450,"stock":5}`,
		201, `{"mensaje":"celular registrado correctamente"}`)

	solicitudHTTP(t, servidor, "GET", "/celulares/iPhone%2014", "", 200,
		`{"marca":"Apple","modelo":"iPhone 14","precio":450,"stock":5}`)

	solicitudHTTP(t, servidor, "PUT", "/celulares/iPhone%2014",
		`{"precio":350,"stock":8}`,
		200, `{"mensaje":"celular modificado correctamente"}`)

	solicitudHTTP(t, servidor, "GET", "/celulares/iPhone%2014", "", 200,
		`{"marca":"Apple","modelo":"iPhone 14","precio":350,"stock":8}`)

	solicitudHTTP(t, servidor, "DELETE", "/celulares/iPhone%2014", "", 200,
		`{"mensaje":"celular eliminado correctamente"}`)

	solicitudHTTP(t, servidor, "GET", "/celulares/iPhone%2014", "", 404,
		`{"error":"celular no encontrado"}`)
}

// Comprueba el proceso completo de compra mediante HTTP.
func TestCompraHTTP(t *testing.T) {

	servidor := nuevoServidor()

	solicitudHTTP(t, servidor, "POST", "/carrito",
		`{"modelo":"iPhone 13","cantidad":2}`,
		200, `{"mensaje":"celular agregado al carrito"}`)

	solicitudHTTP(t, servidor, "GET", "/carrito", "", 200,
		`{"productos":[{"marca":"Apple","modelo":"iPhone 13","cantidad":2,"precio":400,"subtotal":800}],"total":800}`)

	solicitudHTTP(t, servidor, "POST", "/compra", "", 200,
		`{"mensaje":"compra realizada correctamente","compra":{"productos":[{"marca":"Apple","modelo":"iPhone 13","cantidad":2,"precio":400,"subtotal":800}],"total":800}}`)

	solicitudHTTP(t, servidor, "GET", "/celulares/iPhone%2013", "", 200,
		`{"marca":"Apple","modelo":"iPhone 13","precio":400,"stock":2}`)

	solicitudHTTP(t, servidor, "GET", "/carrito", "", 200,
		`{"productos":[],"total":0}`)
}

// Comprueba la cancelacion de productos sin modificar el stock.
func TestVaciarCarritoHTTP(t *testing.T) {

	servidor := nuevoServidor()

	solicitudHTTP(t, servidor, "POST", "/carrito",
		`{"modelo":"iPhone 13","cantidad":2}`,
		200, `{"mensaje":"celular agregado al carrito"}`)

	solicitudHTTP(t, servidor, "DELETE", "/carrito", "", 200,
		`{"mensaje":"carrito vaciado correctamente"}`)

	solicitudHTTP(t, servidor, "GET", "/carrito", "", 200,
		`{"productos":[],"total":0}`)

	solicitudHTTP(t, servidor, "GET", "/celulares/iPhone%2013", "", 200,
		`{"marca":"Apple","modelo":"iPhone 13","precio":400,"stock":4}`)
}

// Comprueba el manejo de errores y los codigos de estado HTTP.
func TestErroresHTTP(t *testing.T) {

	servidor := nuevoServidor()

	// Celular inexistente.
	solicitudHTTP(t, servidor, "GET", "/celulares/iPhone%2099", "", 404,
		`{"error":"celular no encontrado"}`)

	// Tipo de uso incorrecto.
	solicitudHTTP(t, servidor, "GET", "/recomendaciones?uso=fotografia", "", 400,
		`{"error":"el tipo de uso no es válido"}`)

	// Stock insuficiente.
	solicitudHTTP(t, servidor, "POST", "/carrito",
		`{"modelo":"iPhone 13","cantidad":100}`,
		409, `{"error":"no hay suficiente stock"}`)

	// Registro duplicado.
	solicitudHTTP(t, servidor, "POST", "/celulares",
		`{"marca":"Apple","modelo":"iPhone 13","precio":400,"stock":4}`,
		409, `{"error":"el celular ya existe"}`)

	// JSON incorrecto.
	solicitudHTTP(t, servidor, "POST", "/celulares",
		`{"marca":`,
		400, `{"error":"datos JSON no válidos"}`)

	// Datos obligatorios incompletos.
	solicitudHTTP(t, servidor, "POST", "/celulares",
		`{"marca":"Apple","modelo":"iPhone 14"}`,
		400, `{"error":"el precio y el stock son obligatorios"}`)

	// Metodo HTTP incorrecto.
	solicitudHTTP(t, servidor, "POST", "/marcas", "", 405,
		`{"error":"método HTTP no permitido"}`)

	// Compra con carrito vacio.
	solicitudHTTP(t, servidor, "POST", "/compra", "", 409,
		`{"error":"el carrito está vacío"}`)

	// Servicio inexistente.
	solicitudHTTP(t, servidor, "GET", "/desconocido", "", 404,
		`{"error":"servicio no encontrado"}`)

	// Comprueba que los errores no alteraron el inventario.
	solicitudHTTP(t, servidor, "GET", "/celulares/iPhone%2013", "", 200,
		`{"marca":"Apple","modelo":"iPhone 13","precio":400,"stock":4}`)

	solicitudHTTP(t, servidor, "GET", "/carrito", "", 200,
		`{"productos":[],"total":0}`)
}
