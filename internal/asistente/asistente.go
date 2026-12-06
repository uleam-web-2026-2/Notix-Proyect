// Package asistente es la función del negocio que usa un modelo: convierte
// una frase («el viernes entregar el informe, prioridad alta, en la columna
// Por hacer del tablero Universidad») en una tarea sugerida, que la persona
// revisa antes de guardar.
//
// No sabe qué proveedor hay detrás: habla con la interfaz Modelo.
package asistente

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"notix/internal/models"
)

// Modelo es lo único que el negocio sabe de la IA: recibe las
// instrucciones y el texto, y devuelve el texto que respondió.
// Cada proveedor (Gemini, Groq) es un adaptador que la cumple.
type Modelo interface {
	Completar(ctx context.Context, instrucciones, texto string) (string, error)
}

var (
	ErrNoEntendio    = errors.New("no se entendió la frase")
	ErrNoDisponible  = errors.New("el asistente no está disponible")
	ErrFraseInvalida = errors.New("la frase está vacía o es muy larga")
)

// Ecuador continental: UTC-5, sin horario de verano. Fija, porque la
// imagen distroless no trae la base de zonas horarias.
var hora = time.FixedZone("Ecuador", -5*60*60)

// Sugerencia es lo que la persona ve en el formulario, para confirmar
// con el POST /tareas de siempre.
type Sugerencia struct {
	ColumnaID   uint       `json:"columna_id"`
	Titulo      string     `json:"titulo"`
	Contenido   string     `json:"contenido"`
	Prioridad   string     `json:"prioridad"` // "baja", "media" o "alta"
	FechaLimite *time.Time `json:"fecha_limite,omitempty"`
}

// Asistente hace el trabajo del negocio.
type Asistente struct {
	modelo   Modelo
	columnas func() ([]models.Columna, error)
	espera   time.Duration // cuánto se espera al modelo, como máximo
}

// Nuevo crea un Asistente. columnas devuelve las columnas disponibles
// (con su Tablero precargado) para armar el contexto del modelo.
func Nuevo(m Modelo, columnas func() ([]models.Columna, error), espera time.Duration) *Asistente {
	return &Asistente{modelo: m, columnas: columnas, espera: espera}
}

// Interpretar pide al modelo la tarea que describe la frase. ahora es
// la hora de la petición en Ecuador.
func (a *Asistente) Interpretar(ctx context.Context, frase string, ahora time.Time) (Sugerencia, error) {
	frase = strings.TrimSpace(frase)
	if frase == "" || len([]rune(frase)) > 300 {
		return Sugerencia{}, ErrFraseInvalida
	}
	cols, err := a.columnas()
	if err != nil {
		return Sugerencia{}, err
	}
	// El tiempo límite: si el modelo tarda más, se corta y se responde igual.
	ctx, cancelar := context.WithTimeout(ctx, a.espera)
	defer cancelar()
	// El proveedor recibe la frase y las instrucciones, que incluyen los
	// nombres de tableros y columnas, pero no los datos de cuenta.
	inicio := time.Now()
	texto, err := a.modelo.Completar(ctx, instrucciones(cols, ahora.In(hora)), frase)
	if err != nil {
		slog.Warn("ia no disponible",
			"detalle", fmt.Sprintf("%s: %v", ErrNoDisponible, err),
			"duracion_ms", time.Since(inicio).Milliseconds(),
		)
		return Sugerencia{}, fmt.Errorf("%w: %v", ErrNoDisponible, err)
	}
	return leer(texto, cols)
}

func instrucciones(cols []models.Columna, ahora time.Time) string {
	var b strings.Builder
	b.WriteString("Eres el asistente de tareas de un gestor de tableros Kanban. ")
	b.WriteString("Convierte la frase del usuario en una tarea sugerida.\n")
	fmt.Fprintf(&b, "Hoy es %s %s (hora de Ecuador). Usa esta fecha para calcular «mañana», «el jueves», «la próxima semana», etc.\n",
		dias[ahora.Weekday()], ahora.Format("2006-01-02 15:04"))
	b.WriteString("Columnas disponibles (tablero: columna_id: nombre):\n")
	for _, c := range cols {
		fmt.Fprintf(&b, "- %s: %d: %s\n", c.Tablero.Titulo, c.ID, c.Nombre)
	}
	b.WriteString(`Responde SOLO un objeto JSON con exactamente estas claves:
"entendido": true si la frase describe una tarea, false si no tiene nada que ver con trabajo.
"columna_id": el id de la columna de la lista, o 0 si la frase no nombra ninguna.
"titulo": título corto y concreto de la tarea, máximo 150 caracteres. No incluyas la fecha en el título.
"contenido": detalles relevantes de la tarea, puede ser cadena vacía. No copies la fecha aquí.
"prioridad": "baja", "media" o "alta" según la urgencia implícita en la frase; "media" si no se menciona.
"fecha_limite": la fecha límite en formato AAAA-MM-DD (zona Ecuador) si la frase menciona un día o plazo, o "" si no.`)
	return b.String()
}

var dias = [...]string{"domingo", "lunes", "martes", "miércoles", "jueves", "viernes", "sábado"}

// leer revisa lo que respondió el modelo. Lo que dice el modelo no se cree
// sin revisar: puede inventar una columna o devolver un título vacío.
func leer(texto string, cols []models.Columna) (Sugerencia, error) {
	// Algunos modelos envuelven el JSON en ```json … ```: se toma lo de adentro.
	if i, j := strings.Index(texto, "{"), strings.LastIndex(texto, "}"); i >= 0 && j > i {
		texto = texto[i : j+1]
	}
	var r struct {
		Entendido   bool   `json:"entendido"`
		ColumnaID   uint   `json:"columna_id"`
		Titulo      string `json:"titulo"`
		Contenido   string `json:"contenido"`
		Prioridad   string `json:"prioridad"`
		FechaLimite string `json:"fecha_limite"` // "AAAA-MM-DD" o ""
	}
	if err := json.Unmarshal([]byte(texto), &r); err != nil || !r.Entendido {
		return Sugerencia{}, ErrNoEntendio
	}
	r.Titulo = strings.TrimSpace(r.Titulo)
	if r.Titulo == "" || len([]rune(r.Titulo)) > 150 {
		return Sugerencia{}, ErrNoEntendio
	}
	if len([]rune(r.Contenido)) > 5000 {
		return Sugerencia{}, ErrNoEntendio
	}
	// Si el modelo inventó una columna que no existe, se pone 0 (la elige la persona).
	if r.ColumnaID != 0 && !existeColumna(cols, r.ColumnaID) {
		r.ColumnaID = 0
	}
	// Prioridad: validar; "media" si el modelo devolvió algo inválido.
	prioridad := r.Prioridad
	if prioridad != "baja" && prioridad != "media" && prioridad != "alta" {
		prioridad = "media"
	}
	// Fecha: parsear y descartar si es pasada o inválida, sin rechazar la sugerencia.
	var fechaLimite *time.Time
	if r.FechaLimite != "" {
		if t, err := time.ParseInLocation("2006-01-02", r.FechaLimite, hora); err == nil {
			hoy := time.Now().In(hora).Truncate(24 * time.Hour)
			if !t.Before(hoy) { // solo fechas de hoy en adelante
				fechaLimite = &t
			}
		}
		// Fecha inválida o pasada: se ignora sin rechazar la sugerencia.
	}
	return Sugerencia{ColumnaID: r.ColumnaID, Titulo: r.Titulo, Contenido: r.Contenido, Prioridad: prioridad, FechaLimite: fechaLimite}, nil
}

func existeColumna(cols []models.Columna, id uint) bool {
	for _, c := range cols {
		if c.ID == id {
			return true
		}
	}
	return false
}
