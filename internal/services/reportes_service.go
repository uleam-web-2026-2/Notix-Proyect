package services

import (
	"fmt"

	"notix/internal/models"
)

// ReporteRepository es lo que el servicio de reportes necesita.
// Los resolvedores llaman a ReporteService; ReporteService llama a este
// repositorio. Los manejadores gráficos no conocen la base.
type ReporteRepository interface {
	// TareasPorTablero devuelve las tareas de un tablero, con su columna.
	TareasPorTablero(tableroID uint) ([]models.Tarea, error)
	// ColumnasPorTablero devuelve las columnas ordenadas de un tablero.
	ColumnasPorTablero(tableroID uint) ([]models.Columna, error)
}

// PagoPorMetodo es una fila del resumen de pagos que consulta GraphQL.
type PagoPorMetodo struct {
	Metodo       string
	Cantidad     int32
	MontoCobrado int32
}

// ReportePagosRepository agrega las solicitudes por medio de pago.
type ReportePagosRepository interface {
	PagosPorMetodo() ([]PagoPorMetodo, error)
}

// ReporteService calcula los reportes a partir de los datos del repositorio.
// La revisión del rol (solo propietario) la hace el handler GraphQL en un
// único lugar, antes de llamar a estos métodos.
type ReporteService struct {
	repo      ReporteRepository
	tablRepo  TableroRepository
	pagosRepo ReportePagosRepository
}

func NewReporteService(repo ReporteRepository, tablRepo TableroRepository) *ReporteService {
	return &ReporteService{repo: repo, tablRepo: tablRepo}
}

// PagosCon conecta el repositorio que agrega las solicitudes por método.
func (s *ReporteService) PagosCon(repo ReportePagosRepository) { s.pagosRepo = repo }

// PagosPorMetodo devuelve los totales agrupados por el método registrado.
func (s *ReporteService) PagosPorMetodo() ([]PagoPorMetodo, error) {
	if s.pagosRepo == nil {
		return nil, fmt.Errorf("repositorio de reporte de pagos sin configurar")
	}
	return s.pagosRepo.PagosPorMetodo()
}

// FilaTablaCols es la vista que devuelve tareasPorColumna.
type FilaTablaCols struct {
	Tablero  models.Tablero
	Columnas []ColConTareas
}

type ColConTareas struct {
	Columna models.Columna
	Tareas  []models.Tarea
}

// FilaTablaProps es la vista que devuelve tareasPorPrioridad.
type FilaTablaProps struct {
	Tablero     models.Tablero
	Prioridades []GrupoPrioridad
}

type GrupoPrioridad struct {
	Prioridad string
	Total     int
}

// TareasPorColumna: para cada tablero del usuario, agrupa las tareas por
// columna. El repositorio devuelve las tareas sin cargar sus columnas; aquí
// se agrupan en memoria.
func (s *ReporteService) TareasPorColumna(userID uint) ([]FilaTablaCols, error) {
	tableros, err := s.tablRepo.ListarPara(userID)
	if err != nil {
		return nil, err
	}
	var resultado []FilaTablaCols
	for _, t := range tableros {
		cols, err := s.repo.ColumnasPorTablero(t.ID)
		if err != nil {
			return nil, err
		}
		tareas, err := s.repo.TareasPorTablero(t.ID)
		if err != nil {
			return nil, err
		}
		// Índice de tareas por columna.
		porCol := map[uint][]models.Tarea{}
		for _, tarea := range tareas {
			porCol[tarea.ColumnaID] = append(porCol[tarea.ColumnaID], tarea)
		}
		var ccTareas []ColConTareas
		for _, c := range cols {
			ccTareas = append(ccTareas, ColConTareas{Columna: c, Tareas: porCol[c.ID]})
		}
		resultado = append(resultado, FilaTablaCols{Tablero: t, Columnas: ccTareas})
	}
	return resultado, nil
}

// TareasPorPrioridad: para cada tablero del usuario, cuenta las tareas por
// prioridad (baja, media, alta).
func (s *ReporteService) TareasPorPrioridad(userID uint) ([]FilaTablaProps, error) {
	tableros, err := s.tablRepo.ListarPara(userID)
	if err != nil {
		return nil, err
	}
	var resultado []FilaTablaProps
	for _, t := range tableros {
		tareas, err := s.repo.TareasPorTablero(t.ID)
		if err != nil {
			return nil, err
		}
		conteo := map[string]int{"baja": 0, "media": 0, "alta": 0}
		for _, tarea := range tareas {
			conteo[tarea.Prioridad]++
		}
		prioridades := []GrupoPrioridad{
			{Prioridad: "alta", Total: conteo["alta"]},
			{Prioridad: "media", Total: conteo["media"]},
			{Prioridad: "baja", Total: conteo["baja"]},
		}
		resultado = append(resultado, FilaTablaProps{Tablero: t, Prioridades: prioridades})
	}
	return resultado, nil
}
