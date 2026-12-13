package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/JerDDL360/sistema-gestion-escuela-surf/sistema"
)

// crearServidorPrueba crea un servidor independiente para cada prueba.
func crearServidorPrueba() http.Handler {
	escuela := sistema.NewSistema()
	servidor := NuevoServidor(escuela)
	return servidor.Handler()
}

// TestHealth comprueba que el servidor informe correctamente su estado.
func TestHealth(t *testing.T) {
	handler := crearServidorPrueba()

	request := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("Se esperaba HTTP 200, se obtuvo %d", response.Code)
	}

	if !bytes.Contains(response.Body.Bytes(), []byte("activo")) {
		t.Error("La respuesta no contiene el estado activo")
	}
}

// TestRutasGET comprueba que los endpoints de consulta respondan correctamente.
func TestRutasGET(t *testing.T) {
	handler := crearServidorPrueba()

	rutas := []string{
		"/api/alumnos",
		"/api/instructores",
		"/api/clases",
		"/api/reservas",
		"/api/evaluaciones",
		"/api/resumen",
	}

	for _, ruta := range rutas {
		t.Run(ruta, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, ruta, nil)
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			if response.Code != http.StatusOK {
				t.Errorf(
					"Ruta %s: se esperaba HTTP 200, se obtuvo %d",
					ruta,
					response.Code,
				)
			}

			if !json.Valid(response.Body.Bytes()) {
				t.Errorf("La ruta %s no devolvio JSON valido", ruta)
			}
		})
	}
}

// TestRegistrarYBuscarAlumno comprueba el registro y la consulta por ID.
func TestRegistrarYBuscarAlumno(t *testing.T) {
	handler := crearServidorPrueba()

	datos := AlumnoJSON{
		ID:       1,
		Nombre:   "Valentina",
		Edad:     22,
		Telefono: "0987654327",
		Nivel:    "Principiante",
	}

	cuerpo, err := json.Marshal(datos)
	if err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/alumnos",
		bytes.NewBuffer(cuerpo),
	)
	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf(
			"Se esperaba HTTP 201 al registrar, se obtuvo %d: %s",
			response.Code,
			response.Body.String(),
		)
	}

	requestConsulta := httptest.NewRequest(
		http.MethodGet,
		"/api/alumnos/1",
		nil,
	)
	responseConsulta := httptest.NewRecorder()

	handler.ServeHTTP(responseConsulta, requestConsulta)

	if responseConsulta.Code != http.StatusOK {
		t.Fatalf(
			"Se esperaba HTTP 200 al consultar, se obtuvo %d",
			responseConsulta.Code,
		)
	}

	var resultado struct {
		Datos AlumnoJSON `json:"datos"`
	}

	if err := json.Unmarshal(responseConsulta.Body.Bytes(), &resultado); err != nil {
		t.Fatal(err)
	}

	if resultado.Datos.Nombre != "Valentina" {
		t.Errorf(
			"Se esperaba Valentina, se obtuvo %s",
			resultado.Datos.Nombre,
		)
	}
}

// TestRechazarAlumnoDuplicado comprueba que no se repitan los identificadores.
func TestRechazarAlumnoDuplicado(t *testing.T) {
	handler := crearServidorPrueba()

	datos := AlumnoJSON{
		ID:       1,
		Nombre:   "Daniel",
		Edad:     22,
		Telefono: "0987654321",
		Nivel:    "Principiante",
	}

	cuerpo, err := json.Marshal(datos)
	if err != nil {
		t.Fatal(err)
	}

	for intento := 1; intento <= 2; intento++ {
		request := httptest.NewRequest(
			http.MethodPost,
			"/api/alumnos",
			bytes.NewBuffer(cuerpo),
		)
		request.Header.Set("Content-Type", "application/json")

		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)

		if intento == 1 && response.Code != http.StatusCreated {
			t.Fatalf("El primer registro debio ser exitoso")
		}

		if intento == 2 && response.Code != http.StatusConflict {
			t.Errorf(
				"Se esperaba HTTP 409 para el duplicado, se obtuvo %d",
				response.Code,
			)
		}
	}
}

// TestRechazarNivelInvalido comprueba la validacion del nivel del alumno.
func TestRechazarNivelInvalido(t *testing.T) {
	handler := crearServidorPrueba()

	datos := AlumnoJSON{
		ID:       1,
		Nombre:   "Roberto",
		Edad:     25,
		Telefono: "0992222222",
		Nivel:    "Experto",
	}

	cuerpo, err := json.Marshal(datos)
	if err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/alumnos",
		bytes.NewBuffer(cuerpo),
	)
	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Errorf(
			"Se esperaba HTTP 400 para un nivel invalido, se obtuvo %d",
			response.Code,
		)
	}
}

// TestRegistroConcurrente comprueba varios registros simultaneos.
func TestRegistroConcurrente(t *testing.T) {
	handler := crearServidorPrueba()

	const cantidad = 25

	var grupo sync.WaitGroup
	errores := make(chan string, cantidad)

	for id := 1; id <= cantidad; id++ {
		grupo.Add(1)

		go func(id int) {
			defer grupo.Done()

			datos := AlumnoJSON{
				ID:       id,
				Nombre:   fmt.Sprintf("Alumno%d", id),
				Edad:     20,
				Telefono: fmt.Sprintf("098765%04d", id),
				Nivel:    "Principiante",
			}

			cuerpo, err := json.Marshal(datos)
			if err != nil {
				errores <- fmt.Sprintf("Error al convertir alumno %d: %v", id, err)
				return
			}

			request := httptest.NewRequest(
				http.MethodPost,
				"/api/alumnos",
				bytes.NewBuffer(cuerpo),
			)
			request.Header.Set("Content-Type", "application/json")

			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)

			if response.Code != http.StatusCreated {
				errores <- fmt.Sprintf(
					"Alumno %d: se esperaba HTTP 201, se obtuvo %d",
					id,
					response.Code,
				)
			}
		}(id)
	}

	grupo.Wait()
	close(errores)

	for err := range errores {
		t.Error(err)
	}

	request := httptest.NewRequest(http.MethodGet, "/api/alumnos", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	var resultado struct {
		Datos []AlumnoJSON `json:"datos"`
	}

	if err := json.Unmarshal(response.Body.Bytes(), &resultado); err != nil {
		t.Fatal(err)
	}

	if len(resultado.Datos) != cantidad {
		t.Errorf(
			"Se esperaban %d alumnos registrados, se encontraron %d",
			cantidad,
			len(resultado.Datos),
		)
	}
}
