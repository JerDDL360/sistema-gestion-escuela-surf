package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/JerDDL360/sistema-gestion-escuela-surf/alumnos"
	"github.com/JerDDL360/sistema-gestion-escuela-surf/sistema"
)

type Servidor struct {
	escuela *sistema.Sistema
	mutex   sync.RWMutex
}

type AlumnoJSON struct {
	ID       int    `json:"id"`
	Nombre   string `json:"nombre"`
	Edad     int    `json:"edad"`
	Telefono string `json:"telefono"`
	Nivel    string `json:"nivel"`
}

type Respuesta struct {
	Mensaje string `json:"mensaje"`
	Error   string `json:"error,omitempty"`
	Datos   any    `json:"datos,omitempty"`
}

func NuevoServidor(escuela *sistema.Sistema) *Servidor {
	return &Servidor{escuela: escuela}
}

func (s *Servidor) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", s.health)
	mux.HandleFunc("GET /api/alumnos", s.listarAlumnos)
	mux.HandleFunc("POST /api/alumnos", s.registrarAlumno)
	mux.HandleFunc("GET /api/alumnos/{id}", s.buscarAlumno)
	mux.HandleFunc("GET /api/instructores", s.listarInstructores)
	mux.HandleFunc("GET /api/clases", s.listarClases)
	mux.HandleFunc("GET /api/reservas", s.listarReservas)
	mux.HandleFunc("GET /api/evaluaciones", s.listarEvaluaciones)
	mux.HandleFunc("GET /api/resumen", s.resumen)

	return mux
}

func responderJSON(w http.ResponseWriter, estado int, respuesta Respuesta) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(estado)
	_ = json.NewEncoder(w).Encode(respuesta)
}

func (s *Servidor) health(w http.ResponseWriter, r *http.Request) {
	responderJSON(w, http.StatusOK, Respuesta{
		Mensaje: "Servidor de la Escuela de Surf funcionando correctamente",
		Datos: map[string]any{
			"estado": "activo",
			"fecha":  time.Now().Format(time.RFC3339),
		},
	})
}

func (s *Servidor) listarAlumnos(w http.ResponseWriter, r *http.Request) {
	s.mutex.RLock()
	lista := s.escuela.ListarAlumnos()

	resultado := make([]AlumnoJSON, 0, len(lista))
	for _, a := range lista {
		resultado = append(resultado, AlumnoJSON{
			ID: a.ID(), Nombre: a.Nombre(), Edad: a.Edad(),
			Telefono: a.Telefono(), Nivel: a.Nivel(),
		})
	}
	s.mutex.RUnlock()

	responderJSON(w, http.StatusOK, Respuesta{
		Mensaje: "Lista de alumnos obtenida correctamente",
		Datos:   resultado,
	})
}

func (s *Servidor) registrarAlumno(w http.ResponseWriter, r *http.Request) {
	var datos AlumnoJSON

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(&datos); err != nil {
		responderJSON(w, http.StatusBadRequest, Respuesta{
			Mensaje: "No se pudo interpretar el JSON",
			Error:   err.Error(),
		})
		return
	}

	alumno, err := alumnos.NewAlumno(
		datos.ID, datos.Nombre, datos.Edad,
		datos.Telefono, datos.Nivel,
	)
	if err != nil {
		responderJSON(w, http.StatusBadRequest, Respuesta{
			Mensaje: "Los datos del alumno no son válidos",
			Error:   err.Error(),
		})
		return
	}

	s.mutex.Lock()
	err = s.escuela.RegistrarAlumno(alumno)
	s.mutex.Unlock()

	if err != nil {
		responderJSON(w, http.StatusConflict, Respuesta{
			Mensaje: "No se pudo registrar el alumno",
			Error:   err.Error(),
		})
		return
	}

	responderJSON(w, http.StatusCreated, Respuesta{
		Mensaje: "Alumno registrado correctamente",
		Datos:   datos,
	})
}

func (s *Servidor) buscarAlumno(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		responderJSON(w, http.StatusBadRequest, Respuesta{
			Mensaje: "El ID debe ser un número positivo",
		})
		return
	}

	s.mutex.RLock()
	a, err := s.escuela.BuscarAlumno(id)

	var resultado AlumnoJSON
	if err == nil {
		resultado = AlumnoJSON{
			ID: a.ID(), Nombre: a.Nombre(), Edad: a.Edad(),
			Telefono: a.Telefono(), Nivel: a.Nivel(),
		}
	}
	s.mutex.RUnlock()

	if err != nil {
		responderJSON(w, http.StatusNotFound, Respuesta{
			Mensaje: "Alumno no encontrado",
			Error:   err.Error(),
		})
		return
	}

	responderJSON(w, http.StatusOK, Respuesta{
		Mensaje: "Alumno encontrado",
		Datos:   resultado,
	})
}

func (s *Servidor) listarInstructores(w http.ResponseWriter, r *http.Request) {
	s.mutex.RLock()
	lista := s.escuela.ListarInstructores()

	resultado := make([]map[string]any, 0, len(lista))
	for _, i := range lista {
		resultado = append(resultado, map[string]any{
			"id": i.ID(), "nombre": i.Nombre(),
			"telefono": i.Telefono(), "especialidad": i.Especialidad(),
		})
	}
	s.mutex.RUnlock()

	responderJSON(w, http.StatusOK, Respuesta{
		Mensaje: "Lista de instructores obtenida",
		Datos:   resultado,
	})
}

func (s *Servidor) listarClases(w http.ResponseWriter, r *http.Request) {
	s.mutex.RLock()
	lista := s.escuela.ListarClases()

	resultado := make([]map[string]any, 0, len(lista))
	for _, c := range lista {
		resultado = append(resultado, map[string]any{
			"id": c.ID(), "nombre": c.Nombre(),
			"fecha":         c.Fecha().Format(time.RFC3339),
			"nivel":         c.NivelRequerido(),
			"instructor_id": c.InstructorID(),
			"cupo_maximo":   c.CupoMaximo(),
		})
	}
	s.mutex.RUnlock()

	responderJSON(w, http.StatusOK, Respuesta{
		Mensaje: "Lista de clases obtenida",
		Datos:   resultado,
	})
}

func (s *Servidor) listarReservas(w http.ResponseWriter, r *http.Request) {
	s.mutex.RLock()
	lista := s.escuela.ListarReservas()

	resultado := make([]map[string]any, 0, len(lista))
	for _, reserva := range lista {
		resultado = append(resultado, map[string]any{
			"id": reserva.ID(), "alumno_id": reserva.AlumnoID(),
			"clase_id": reserva.ClaseID(), "estado": reserva.Estado(),
		})
	}
	s.mutex.RUnlock()

	responderJSON(w, http.StatusOK, Respuesta{
		Mensaje: "Lista de reservas obtenida",
		Datos:   resultado,
	})
}

func (s *Servidor) listarEvaluaciones(w http.ResponseWriter, r *http.Request) {
	s.mutex.RLock()
	lista := s.escuela.ListarEvaluaciones()

	resultado := make([]map[string]any, 0, len(lista))
	for _, e := range lista {
		resultado = append(resultado, map[string]any{
			"id": e.ID(), "alumno_id": e.AlumnoID(),
			"clase_id": e.ClaseID(), "equilibrio": e.Equilibrio(),
			"remada": e.Remada(), "control_tabla": e.ControlTabla(),
			"promedio":      e.CalcularPromedio(),
			"observaciones": e.Observaciones(),
		})
	}
	s.mutex.RUnlock()

	responderJSON(w, http.StatusOK, Respuesta{
		Mensaje: "Lista de evaluaciones obtenida",
		Datos:   resultado,
	})
}

func (s *Servidor) resumen(w http.ResponseWriter, r *http.Request) {
	s.mutex.RLock()
	datos := map[string]int{
		"alumnos":      len(s.escuela.ListarAlumnos()),
		"instructores": len(s.escuela.ListarInstructores()),
		"clases":       len(s.escuela.ListarClases()),
		"reservas":     len(s.escuela.ListarReservas()),
		"evaluaciones": len(s.escuela.ListarEvaluaciones()),
	}
	s.mutex.RUnlock()

	responderJSON(w, http.StatusOK, Respuesta{
		Mensaje: "Resumen general de la escuela de surf",
		Datos:   datos,
	})
}
