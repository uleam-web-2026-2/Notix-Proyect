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
	ColumnaID   uint       `json:"columna_id"`            // 0 si la frase no nombra una columna
	Titulo      string     `json:"titulo"`
	Contenido   string     `json:"contenido"`
	FechaLimite *time.Time `json:"fecha_limite,omitempty"` // nil si la frase no menciona fecha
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
	// Al modelo va solo la frase: ni el nombre ni el correo de la persona.
	texto, err := a.modelo.Completar(ctx, instrucciones(cols, ahora.In(hora)), frase)
	if err != nil {
		return Sugerencia{}, fmt.Errorf("%w: %v", ErrNoDisponible, err)
	}
	return leer(texto, cols)
}

func instrucciones(cols []models.Columna, ahora time.Time) string {
	var b strings.Builder
	b.WriteString("Eres el asistente de tareas de un gestor de tableros Kanban. ")
	b.WriteString("Convierte la frase del usuario en una tarea sugerida.\n")
	fmt.Fprintf(&b, "Ahora es %s %s (hora de Ecuador).\n", dias[ahora.Weekday()], ahora.Format("2006-01-02 15:04"))
	b.WriteString("Columnas disponibles (tablero: columna_id: nombre):\n")
	for _, c := range cols {
		fmt.Fprintf(&b, "- %s: %d: %s\n", c.Tablero.Titulo, c.ID, c.Nombre)
	}
	b.WriteString(`Responde solo un objeto JSON con estas claves:
"entendido": true si la frase describe una tarea, false si no;
"columna_id": el id de la columna de la lista, o 0 si la frase no la nombra;
"titulo": título corto de la tarea, máximo 150 caracteres;
"contenido": descripción opcional, puede ser cadena vacía — sin mencionar fechas aquí;
"fecha_limite": fecha en formato "2006-01-02" (zona Ecuador) si la frase menciona una fecha o día, o null si no.`)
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
		FechaLimite string `json:"fecha_limite"` // "2006-01-02" o ""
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
	var fechaLimite *time.Time
	if r.FechaLimite != "" {
		if t, err := time.ParseInLocation("2006-01-02", r.FechaLimite, hora); err == nil {
			fechaLimite = &t
		}
		// Si el modelo devolvió una fecha inválida, simplemente se ignora.
	}
	return Sugerencia{ColumnaID: r.ColumnaID, Titulo: r.Titulo, Contenido: r.Contenido, FechaLimite: fechaLimite}, nil
}

func existeColumna(cols []models.Columna, id uint) bool {
	for _, c := range cols {
		if c.ID == id {
			return true
		}
	}
	return false
}
