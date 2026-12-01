package clases

import (
	"fmt"
	"strings"
	"time"
)

// Clase almacena la información de una clase de surf.
type Clase struct {
	id             int
	nombre         string
	fecha          time.Time
	nivelRequerido string
	instructorID   int
	cupoMaximo     int
}

// NewClase crea una clase y valida sus datos.
func NewClase(id int, nombre string, fecha time.Time, nivelRequerido string, instructorID, cupoMaximo int) (*Clase, error) {
	c := &Clase{
		id:             id,
		nombre:         strings.TrimSpace(nombre),
		fecha:          fecha,
		nivelRequerido: strings.TrimSpace(nivelRequerido),
		instructorID:   instructorID,
		cupoMaximo:     cupoMaximo,
	}

	if err := c.Validar(); err != nil {
		return nil, err
	}

	return c, nil
}

// Validar comprueba que los datos de la clase sean correctos.
func (c *Clase) Validar() error {
	if c == nil {
		return fmt.Errorf("la clase no puede ser nula")
	}
	if c.id <= 0 {
		return fmt.Errorf("el ID debe ser mayor que cero")
	}
	if c.nombre == "" {
		return fmt.Errorf("el nombre no puede estar vacío")
	}
	if c.fecha.IsZero() {
		return fmt.Errorf("se debe indicar una fecha válida")
	}

	switch c.nivelRequerido {
	case "Principiante", "Intermedio", "Avanzado":
	default:
		return fmt.Errorf("el nivel no es válido")
	}

	if c.instructorID <= 0 {
		return fmt.Errorf("el instructor debe tener un ID válido")
	}
	if c.cupoMaximo <= 0 {
		return fmt.Errorf("el cupo máximo debe ser mayor que cero")
	}

	return nil
}

// Métodos para consultar los datos de la clase.
func (c *Clase) ID() int                { return c.id }
func (c *Clase) Nombre() string         { return c.nombre }
func (c *Clase) Fecha() time.Time       { return c.fecha }
func (c *Clase) NivelRequerido() string { return c.nivelRequerido }
func (c *Clase) InstructorID() int      { return c.instructorID }
func (c *Clase) CupoMaximo() int        { return c.cupoMaximo }

// SetNombre modifica el nombre de la clase.
func (c *Clase) SetNombre(nombre string) error {
	nombre = strings.TrimSpace(nombre)
	if nombre == "" {
		return fmt.Errorf("el nombre no puede estar vacío")
	}
	c.nombre = nombre
	return nil
}

// SetFecha modifica la fecha de la clase.
func (c *Clase) SetFecha(fecha time.Time) error {
	if fecha.IsZero() {
		return fmt.Errorf("la fecha no es válida")
	}
	c.fecha = fecha
	return nil
}

// SetNivelRequerido modifica el nivel requerido.
func (c *Clase) SetNivelRequerido(nivel string) error {
	nivel = strings.TrimSpace(nivel)

	switch nivel {
	case "Principiante", "Intermedio", "Avanzado":
		c.nivelRequerido = nivel
		return nil
	default:
		return fmt.Errorf("el nivel no es válido")
	}
}

// SetInstructorID modifica el instructor de la clase.
func (c *Clase) SetInstructorID(id int) error {
	if id <= 0 {
		return fmt.Errorf("el ID del instructor no es válido")
	}
	c.instructorID = id
	return nil
}

// SetCupoMaximo modifica el cupo máximo.
func (c *Clase) SetCupoMaximo(cupo int) error {
	if cupo <= 0 {
		return fmt.Errorf("el cupo debe ser mayor que cero")
	}
	c.cupoMaximo = cupo
	return nil
}
