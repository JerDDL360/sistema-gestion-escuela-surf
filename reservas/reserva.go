package reservas

import "fmt"

// Reserva guarda los datos de la inscripción a una clase.
type Reserva struct {
	id       int
	alumnoID int
	claseID  int
	estado   string
}

// NewReserva crea una reserva y comprueba que sus datos sean válidos.
func NewReserva(id, alumnoID, claseID int, estado string) (*Reserva, error) {
	r := &Reserva{
		id:       id,
		alumnoID: alumnoID,
		claseID:  claseID,
		estado:   estado,
	}

	if err := r.Validar(); err != nil {
		return nil, err
	}

	return r, nil
}

// Validar comprueba que los datos de la reserva sean correctos.
func (r *Reserva) Validar() error {
	if r == nil {
		return fmt.Errorf("la reserva no puede ser nula")
	}
	if r.id <= 0 {
		return fmt.Errorf("el ID debe ser mayor que cero")
	}
	if r.alumnoID <= 0 {
		return fmt.Errorf("se debe indicar un alumno válido")
	}
	if r.claseID <= 0 {
		return fmt.Errorf("se debe indicar una clase válida")
	}

	switch r.estado {
	case "Confirmada", "Cancelada":
		return nil
	default:
		return fmt.Errorf("el estado debe ser Confirmada o Cancelada")
	}
}

// Métodos para consultar los datos de la reserva.
func (r *Reserva) ID() int {
	return r.id
}

func (r *Reserva) AlumnoID() int {
	return r.alumnoID
}

func (r *Reserva) ClaseID() int {
	return r.claseID
}

func (r *Reserva) Estado() string {
	return r.estado
}

// SetEstado permite cambiar el estado de la reserva.
func (r *Reserva) SetEstado(estado string) error {
	switch estado {
	case "Confirmada", "Cancelada":
		r.estado = estado
		return nil
	default:
		return fmt.Errorf("el estado debe ser Confirmada o Cancelada")
	}
}
