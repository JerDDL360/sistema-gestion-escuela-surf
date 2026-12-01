package seguimiento

import "fmt"

// Evaluacion guarda los resultados de un alumno durante una clase.
type Evaluacion struct {
	id            int
	alumnoID      int
	claseID       int
	equilibrio    int
	remada        int
	controlTabla  int
	observaciones string
}

// NewEvaluacion crea una evaluación y comprueba que sus datos sean válidos.
func NewEvaluacion(id, alumnoID, claseID, equilibrio, remada, controlTabla int, observaciones string) (*Evaluacion, error) {
	e := &Evaluacion{
		id:            id,
		alumnoID:      alumnoID,
		claseID:       claseID,
		equilibrio:    equilibrio,
		remada:        remada,
		controlTabla:  controlTabla,
		observaciones: observaciones,
	}

	if err := e.Validar(); err != nil {
		return nil, err
	}

	return e, nil
}

// Validar comprueba que los datos de la evaluación sean correctos.
func (e *Evaluacion) Validar() error {
	if e == nil {
		return fmt.Errorf("la evaluación no puede ser nula")
	}
	if e.id <= 0 {
		return fmt.Errorf("el ID debe ser mayor que cero")
	}
	if e.alumnoID <= 0 || e.claseID <= 0 {
		return fmt.Errorf("se debe indicar un alumno y una clase válidos")
	}
	if e.equilibrio < 1 || e.equilibrio > 5 {
		return fmt.Errorf("el equilibrio debe tener una puntuación del 1 al 5")
	}
	if e.remada < 1 || e.remada > 5 {
		return fmt.Errorf("la remada debe tener una puntuación del 1 al 5")
	}
	if e.controlTabla < 1 || e.controlTabla > 5 {
		return fmt.Errorf("el control de la tabla debe tener una puntuación del 1 al 5")
	}

	return nil
}

// Métodos para consultar los datos de la evaluación.
func (e *Evaluacion) ID() int {
	return e.id
}

func (e *Evaluacion) AlumnoID() int {
	return e.alumnoID
}

func (e *Evaluacion) ClaseID() int {
	return e.claseID
}

func (e *Evaluacion) Equilibrio() int {
	return e.equilibrio
}

func (e *Evaluacion) Remada() int {
	return e.remada
}

func (e *Evaluacion) ControlTabla() int {
	return e.controlTabla
}

func (e *Evaluacion) Observaciones() string {
	return e.observaciones
}

// CalcularPromedio obtiene el promedio de las tres puntuaciones.
func (e *Evaluacion) CalcularPromedio() float64 {
	return float64(e.equilibrio+e.remada+e.controlTabla) / 3
}

// Métodos para modificar los datos de forma controlada.
func (e *Evaluacion) SetEquilibrio(puntuacion int) error {
	if puntuacion < 1 || puntuacion > 5 {
		return fmt.Errorf("el equilibrio debe tener una puntuación del 1 al 5")
	}

	e.equilibrio = puntuacion
	return nil
}

func (e *Evaluacion) SetRemada(puntuacion int) error {
	if puntuacion < 1 || puntuacion > 5 {
		return fmt.Errorf("la remada debe tener una puntuación del 1 al 5")
	}

	e.remada = puntuacion
	return nil
}

func (e *Evaluacion) SetControlTabla(puntuacion int) error {
	if puntuacion < 1 || puntuacion > 5 {
		return fmt.Errorf("el control de la tabla debe tener una puntuación del 1 al 5")
	}

	e.controlTabla = puntuacion
	return nil
}

func (e *Evaluacion) SetObservaciones(observaciones string) {
	e.observaciones = observaciones
}
