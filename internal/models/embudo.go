package models

import "time"

// EventoEmbudo es la fila del embudo de cada usuario real: por dónde llegó,
// cuándo se registró y cuándo completó la operación con el cupón. La tabla
// la crea la migración 0002_eventos_embudo.sql, no AutoMigrate: por eso no
// está en la lista de MigrateAndSeed.
//
// Una fila por usuario (usuario_id UNIQUE). Las cuentas seed no tienen fila.
// llegada_en es la fecha real en que el cliente vio ?ref= por primera vez,
// enviada en POST /registro; nunca se copia de registrado_en. operacion_en
// se escribe una sola vez, con WHERE operacion_en IS NULL.
type EventoEmbudo struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	UsuarioID    uint       `gorm:"not null;uniqueIndex" json:"usuario_id"`
	Origen       string     `gorm:"not null;default:''" json:"origen"`
	LlegadaEn    time.Time  `gorm:"not null" json:"llegada_en"`
	RegistradoEn time.Time  `gorm:"not null" json:"registrado_en"`
	OperacionEn  *time.Time `json:"operacion_en,omitempty"`
}

func (EventoEmbudo) TableName() string { return "eventos_embudo" }

// DatosRegistro es lo que el repositorio necesita para crear una cuenta y
// su fila del embudo. Vive aquí (models) para que el paquete repository no
// tenga que importar services: así no hay ciclo de importación.
type DatosRegistro struct {
	Nombre         string
	Correo         string
	Origen         string
	AceptaContacto bool
}
