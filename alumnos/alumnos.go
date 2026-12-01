package alumnos

import (
	"fmt"
	"strings"
)

// Alumno guarda los datos de cada estudiante.
type Alumno struct {
	id       int
	nombre   string
	edad     int
	telefono string
	nivel    string
}

// NewAlumno crea un alumno y comprueba que sus datos sean válidos.
func NewAlumno(id int, nombre string, edad int, telefono, nivel string) (*Alumno, error) {
	a := &Alumno{
		id:       id,
		nombre:   nombre,
		edad:     edad,
		telefono: telefono,
		nivel:    nivel,
	}

	if err := a.Validar(); err != nil {
		return nil, err
	}

	return a, nil
}

// Validar comprueba que los datos del alumno sean correctos.
func (a *Alumno) Validar() error {
	if a == nil {
		return fmt.Errorf("el alumno no puede ser nulo")
	}
	if a.id <= 0 {
		return fmt.Errorf("el ID debe ser mayor que cero")
	}
	if strings.TrimSpace(a.nombre) == "" {
		return fmt.Errorf("el nombre no puede estar vacío")
	}
	if a.edad <= 0 {
		return fmt.Errorf("la edad debe ser mayor que cero")
	}

	switch a.nivel {
	case "Principiante", "Intermedio", "Avanzado":
		return nil
	default:
		return fmt.Errorf("el nivel debe ser Principiante, Intermedio o Avanzado")
	}
}

// Métodos para consultar los datos del alumno.
func (a *Alumno) ID() int {
	return a.id
}

func (a *Alumno) Nombre() string {
	return a.nombre
}

func (a *Alumno) Edad() int {
	return a.edad
}

func (a *Alumno) Telefono() string {
	return a.telefono
}

func (a *Alumno) Nivel() string {
	return a.nivel
}

// Métodos para modificar los datos de forma controlada.
func (a *Alumno) SetNombre(nombre string) error {
	if strings.TrimSpace(nombre) == "" {
		return fmt.Errorf("el nombre no puede estar vacío")
	}

	a.nombre = strings.TrimSpace(nombre)
	return nil
}

func (a *Alumno) SetEdad(edad int) error {
	if edad <= 0 {
		return fmt.Errorf("la edad debe ser mayor que cero")
	}

	a.edad = edad
	return nil
}

func (a *Alumno) SetTelefono(telefono string) {
	a.telefono = strings.TrimSpace(telefono)
}

func (a *Alumno) SetNivel(nivel string) error {
	switch nivel {
	case "Principiante", "Intermedio", "Avanzado":
		a.nivel = nivel
		return nil
	default:
		return fmt.Errorf("el nivel debe ser Principiante, Intermedio o Avanzado")
	}
}
