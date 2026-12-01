package sistema

import (
	"fmt"
	"sort"
	"time"

	"github.com/JerDDL360/sistema-gestion-escuela-surf/alumnos"
	"github.com/JerDDL360/sistema-gestion-escuela-surf/clases"
	"github.com/JerDDL360/sistema-gestion-escuela-surf/instructores"
	"github.com/JerDDL360/sistema-gestion-escuela-surf/reservas"
	"github.com/JerDDL360/sistema-gestion-escuela-surf/seguimiento"
)

// Validable permite validar diferentes elementos del sistema.
type Validable interface {
	Validar() error
}

// validarElemento utiliza la interfaz para comprobar los datos.
func validarElemento(elemento Validable) error {
	return elemento.Validar()
}

// Sistema coordina los módulos de la escuela de surf.
type Sistema struct {
	alumnos      map[int]*alumnos.Alumno
	instructores map[int]*instructores.Instructor
	clases       map[int]*clases.Clase
	reservas     map[int]*reservas.Reserva
	evaluaciones map[int]*seguimiento.Evaluacion
}

// NewSistema inicializa los registros del sistema.
func NewSistema() *Sistema {
	return &Sistema{
		alumnos:      make(map[int]*alumnos.Alumno),
		instructores: make(map[int]*instructores.Instructor),
		clases:       make(map[int]*clases.Clase),
		reservas:     make(map[int]*reservas.Reserva),
		evaluaciones: make(map[int]*seguimiento.Evaluacion),
	}
}

// RegistrarAlumno incorpora un alumno al sistema.
func (s *Sistema) RegistrarAlumno(alumno *alumnos.Alumno) error {
	if s == nil || alumno == nil {
		return fmt.Errorf("el sistema y el alumno deben estar inicializados")
	}
	if err := validarElemento(alumno); err != nil {
		return err
	}
	if _, existe := s.alumnos[alumno.ID()]; existe {
		return fmt.Errorf("ya existe un alumno con ese ID")
	}

	s.alumnos[alumno.ID()] = alumno
	return nil
}

func (s *Sistema) BuscarAlumno(id int) (*alumnos.Alumno, error) {
	if s == nil {
		return nil, fmt.Errorf("el sistema no está inicializado")
	}
	alumno, existe := s.alumnos[id]
	if !existe {
		return nil, fmt.Errorf("no se encontró el alumno con ID %d", id)
	}
	return alumno, nil
}

func (s *Sistema) ListarAlumnos() []*alumnos.Alumno {
	if s == nil {
		return nil
	}
	lista := make([]*alumnos.Alumno, 0, len(s.alumnos))
	for _, alumno := range s.alumnos {
		lista = append(lista, alumno)
	}
	sort.Slice(lista, func(i, j int) bool {
		return lista[i].ID() < lista[j].ID()
	})
	return lista
}

func (s *Sistema) ActualizarAlumno(id int, nombre string, edad int, telefono, nivel string) error {
	if s == nil {
		return fmt.Errorf("el sistema no está inicializado")
	}
	if _, existe := s.alumnos[id]; !existe {
		return fmt.Errorf("no se encontró el alumno con ID %d", id)
	}
	actualizado, err := alumnos.NewAlumno(id, nombre, edad, telefono, nivel)
	if err != nil {
		return err
	}
	s.alumnos[id] = actualizado
	return nil
}

func (s *Sistema) EliminarAlumno(id int) error {
	if s == nil {
		return fmt.Errorf("el sistema no está inicializado")
	}
	if _, existe := s.alumnos[id]; !existe {
		return fmt.Errorf("no se encontró el alumno con ID %d", id)
	}
	for _, r := range s.reservas {
		if r.AlumnoID() == id {
			return fmt.Errorf("el alumno tiene reservas asociadas")
		}
	}
	for _, e := range s.evaluaciones {
		if e.AlumnoID() == id {
			return fmt.Errorf("el alumno tiene evaluaciones asociadas")
		}
	}
	delete(s.alumnos, id)
	return nil
}

// RegistrarInstructor incorpora un instructor al sistema.
func (s *Sistema) RegistrarInstructor(instructor *instructores.Instructor) error {
	if s == nil || instructor == nil {
		return fmt.Errorf("el sistema y el instructor deben estar inicializados")
	}
	if err := validarElemento(instructor); err != nil {
		return err
	}
	if _, existe := s.instructores[instructor.ID()]; existe {
		return fmt.Errorf("ya existe un instructor con ese ID")
	}
	s.instructores[instructor.ID()] = instructor
	return nil
}

func (s *Sistema) BuscarInstructor(id int) (*instructores.Instructor, error) {
	if s == nil {
		return nil, fmt.Errorf("el sistema no está inicializado")
	}
	instructor, existe := s.instructores[id]
	if !existe {
		return nil, fmt.Errorf("no se encontró el instructor con ID %d", id)
	}
	return instructor, nil
}

func (s *Sistema) ListarInstructores() []*instructores.Instructor {
	if s == nil {
		return nil
	}
	lista := make([]*instructores.Instructor, 0, len(s.instructores))
	for _, instructor := range s.instructores {
		lista = append(lista, instructor)
	}
	sort.Slice(lista, func(i, j int) bool {
		return lista[i].ID() < lista[j].ID()
	})
	return lista
}

func (s *Sistema) ActualizarInstructor(id int, nombre, telefono, especialidad string) error {
	if s == nil {
		return fmt.Errorf("el sistema no está inicializado")
	}
	if _, existe := s.instructores[id]; !existe {
		return fmt.Errorf("no se encontró el instructor con ID %d", id)
	}
	actualizado, err := instructores.NewInstructor(id, nombre, telefono, especialidad)
	if err != nil {
		return err
	}
	s.instructores[id] = actualizado
	return nil
}

func (s *Sistema) EliminarInstructor(id int) error {
	if s == nil {
		return fmt.Errorf("el sistema no está inicializado")
	}
	if _, existe := s.instructores[id]; !existe {
		return fmt.Errorf("no se encontró el instructor con ID %d", id)
	}
	for _, clase := range s.clases {
		if clase.InstructorID() == id {
			return fmt.Errorf("el instructor tiene clases asociadas")
		}
	}
	delete(s.instructores, id)
	return nil
}

// RegistrarClase incorpora una clase al sistema.
func (s *Sistema) RegistrarClase(clase *clases.Clase) error {
	if s == nil || clase == nil {
		return fmt.Errorf("el sistema y la clase deben estar inicializados")
	}
	if err := validarElemento(clase); err != nil {
		return err
	}
	if _, existe := s.instructores[clase.InstructorID()]; !existe {
		return fmt.Errorf("no existe el instructor indicado")
	}
	if _, existe := s.clases[clase.ID()]; existe {
		return fmt.Errorf("ya existe una clase con ese ID")
	}
	s.clases[clase.ID()] = clase
	return nil
}

func (s *Sistema) BuscarClase(id int) (*clases.Clase, error) {
	if s == nil {
		return nil, fmt.Errorf("el sistema no está inicializado")
	}
	clase, existe := s.clases[id]
	if !existe {
		return nil, fmt.Errorf("no se encontró la clase con ID %d", id)
	}
	return clase, nil
}

func (s *Sistema) ListarClases() []*clases.Clase {
	if s == nil {
		return nil
	}
	lista := make([]*clases.Clase, 0, len(s.clases))
	for _, clase := range s.clases {
		lista = append(lista, clase)
	}
	sort.Slice(lista, func(i, j int) bool {
		return lista[i].ID() < lista[j].ID()
	})
	return lista
}

func (s *Sistema) ActualizarClase(id int, nombre string, fecha time.Time, nivelRequerido string, instructorID, cupoMaximo int) error {
	if s == nil {
		return fmt.Errorf("el sistema no está inicializado")
	}
	if _, existe := s.clases[id]; !existe {
		return fmt.Errorf("no se encontró la clase con ID %d", id)
	}
	if _, existe := s.instructores[instructorID]; !existe {
		return fmt.Errorf("no existe el instructor indicado")
	}
	actualizada, err := clases.NewClase(id, nombre, fecha, nivelRequerido, instructorID, cupoMaximo)
	if err != nil {
		return err
	}
	s.clases[id] = actualizada
	return nil
}

func (s *Sistema) EliminarClase(id int) error {
	if s == nil {
		return fmt.Errorf("el sistema no está inicializado")
	}
	if _, existe := s.clases[id]; !existe {
		return fmt.Errorf("no se encontró la clase con ID %d", id)
	}
	for _, r := range s.reservas {
		if r.ClaseID() == id {
			return fmt.Errorf("la clase tiene reservas asociadas")
		}
	}
	for _, e := range s.evaluaciones {
		if e.ClaseID() == id {
			return fmt.Errorf("la clase tiene evaluaciones asociadas")
		}
	}
	delete(s.clases, id)
	return nil
}

// RegistrarReserva registra una reserva si cumple las reglas del sistema.
func (s *Sistema) RegistrarReserva(reserva *reservas.Reserva) error {
	if s == nil || reserva == nil {
		return fmt.Errorf("el sistema y la reserva deben estar inicializados")
	}
	if err := validarElemento(reserva); err != nil {
		return err
	}
	if reserva.Estado() != "Confirmada" {
		return fmt.Errorf("la nueva reserva debe estar confirmada")
	}
	if _, existe := s.reservas[reserva.ID()]; existe {
		return fmt.Errorf("ya existe una reserva con ese ID")
	}

	alumno, existe := s.alumnos[reserva.AlumnoID()]
	if !existe {
		return fmt.Errorf("no existe el alumno indicado")
	}
	clase, existe := s.clases[reserva.ClaseID()]
	if !existe {
		return fmt.Errorf("no existe la clase indicada")
	}

	niveles := map[string]int{
		"Principiante": 1,
		"Intermedio":   2,
		"Avanzado":     3,
	}
	if niveles[alumno.Nivel()] < niveles[clase.NivelRequerido()] {
		return fmt.Errorf("el nivel del alumno no cumple el requisito")
	}

	cupos := 0
	for _, existente := range s.reservas {
		if existente.Estado() != "Confirmada" {
			continue
		}
		if existente.ClaseID() == reserva.ClaseID() {
			cupos++
		}
		if existente.AlumnoID() == reserva.AlumnoID() &&
			existente.ClaseID() == reserva.ClaseID() {
			return fmt.Errorf("el alumno ya tiene una reserva para esta clase")
		}
	}
	if cupos >= clase.CupoMaximo() {
		return fmt.Errorf("no hay cupos disponibles")
	}

	s.reservas[reserva.ID()] = reserva
	return nil
}

func (s *Sistema) BuscarReserva(id int) (*reservas.Reserva, error) {
	if s == nil {
		return nil, fmt.Errorf("el sistema no está inicializado")
	}
	reserva, existe := s.reservas[id]
	if !existe {
		return nil, fmt.Errorf("no se encontró la reserva con ID %d", id)
	}
	return reserva, nil
}

func (s *Sistema) ListarReservas() []*reservas.Reserva {
	if s == nil {
		return nil
	}
	lista := make([]*reservas.Reserva, 0, len(s.reservas))
	for _, reserva := range s.reservas {
		lista = append(lista, reserva)
	}
	sort.Slice(lista, func(i, j int) bool {
		return lista[i].ID() < lista[j].ID()
	})
	return lista
}

func (s *Sistema) CancelarReserva(id int) error {
	if s == nil {
		return fmt.Errorf("el sistema no está inicializado")
	}
	reserva, existe := s.reservas[id]
	if !existe {
		return fmt.Errorf("no se encontró la reserva con ID %d", id)
	}
	if reserva.Estado() == "Cancelada" {
		return fmt.Errorf("la reserva ya está cancelada")
	}
	return reserva.SetEstado("Cancelada")
}

// RegistrarEvaluacion registra el rendimiento de un alumno en una clase.
func (s *Sistema) RegistrarEvaluacion(evaluacion *seguimiento.Evaluacion) error {
	if s == nil || evaluacion == nil {
		return fmt.Errorf("el sistema y la evaluación deben estar inicializados")
	}
	if err := validarElemento(evaluacion); err != nil {
		return err
	}
	if _, existe := s.evaluaciones[evaluacion.ID()]; existe {
		return fmt.Errorf("ya existe una evaluación con ese ID")
	}
	if _, existe := s.alumnos[evaluacion.AlumnoID()]; !existe {
		return fmt.Errorf("no existe el alumno indicado")
	}
	if _, existe := s.clases[evaluacion.ClaseID()]; !existe {
		return fmt.Errorf("no existe la clase indicada")
	}

	s.evaluaciones[evaluacion.ID()] = evaluacion
	return nil
}

// BuscarEvaluacion busca una evaluación mediante su ID.
func (s *Sistema) BuscarEvaluacion(id int) (*seguimiento.Evaluacion, error) {
	if s == nil {
		return nil, fmt.Errorf("el sistema no está inicializado")
	}
	evaluacion, existe := s.evaluaciones[id]
	if !existe {
		return nil, fmt.Errorf("no se encontró la evaluación con ID %d", id)
	}
	return evaluacion, nil
}

// ListarEvaluaciones devuelve las evaluaciones ordenadas por ID.
func (s *Sistema) ListarEvaluaciones() []*seguimiento.Evaluacion {
	if s == nil {
		return nil
	}
	lista := make([]*seguimiento.Evaluacion, 0, len(s.evaluaciones))
	for _, evaluacion := range s.evaluaciones {
		lista = append(lista, evaluacion)
	}
	sort.Slice(lista, func(i, j int) bool {
		return lista[i].ID() < lista[j].ID()
	})
	return lista
}
