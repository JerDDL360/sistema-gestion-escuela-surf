package instructores

import (
	"fmt"
	"strings"
)

// Instructor guarda los datos de cada instructor de surf.
type Instructor struct {
	id           int
	nombre       string
	telefono     string
	especialidad string
}

// NewInstructor crea un instructor y comprueba que sus datos sean válidos.
func NewInstructor(id int, nombre, telefono, especialidad string) (*Instructor, error) {
	i := &Instructor{
		id:           id,
		nombre:       nombre,
		telefono:     telefono,
		especialidad: especialidad,
	}

	if err := i.Validar(); err != nil {
		return nil, err
	}

	return i, nil
}

// Validar comprueba que los datos del instructor sean correctos.
func (i *Instructor) Validar() error {
	if i == nil {
		return fmt.Errorf("el instructor no puede ser nulo")
	}
	if i.id <= 0 {
		return fmt.Errorf("el ID debe ser mayor que cero")
	}
	if strings.TrimSpace(i.nombre) == "" {
		return fmt.Errorf("el nombre no puede estar vacío")
	}
	if strings.TrimSpace(i.especialidad) == "" {
		return fmt.Errorf("la especialidad no puede estar vacía")
	}

	return nil
}

// Métodos para consultar los datos del instructor.
func (i *Instructor) ID() int {
	return i.id
}

func (i *Instructor) Nombre() string {
	return i.nombre
}

func (i *Instructor) Telefono() string {
	return i.telefono
}

func (i *Instructor) Especialidad() string {
	return i.especialidad
}

// Métodos para modificar los datos de forma controlada.
func (i *Instructor) SetNombre(nombre string) error {
	if strings.TrimSpace(nombre) == "" {
		return fmt.Errorf("el nombre no puede estar vacío")
	}

	i.nombre = strings.TrimSpace(nombre)
	return nil
}

func (i *Instructor) SetTelefono(telefono string) {
	i.telefono = strings.TrimSpace(telefono)
}

func (i *Instructor) SetEspecialidad(especialidad string) error {
	if strings.TrimSpace(especialidad) == "" {
		return fmt.Errorf("la especialidad no puede estar vacía")
	}

	i.especialidad = strings.TrimSpace(especialidad)
	return nil
}
