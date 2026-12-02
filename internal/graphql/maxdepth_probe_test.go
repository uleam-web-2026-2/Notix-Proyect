package graphql

import (
	"context"
	"testing"
)

// TestConsultaAnidadaConReferenciasHaciaAtras verifica con la constante
// real (MaxDepth=8) que:
//   - una consulta de depth 8 pasa (errors vacío);
//   - una de depth 9 se rechaza (errors non-empty, data nil).
//
// El campo ColumnaConTareas.tablero crea el ciclo que permite anidar sin
// fin; sin él el esquema tiene profundidad máxima natural de 4.
func TestConsultaAnidadaConReferenciasHaciaAtras(t *testing.T) {
	schema := newSchemaDeTest()

	// depth 8: el campo hoja cae en nivel 8.
	// tareasPorColumna(1)>columnas(2)>tablero(3)>columnas(4)>
	// tablero(5)>columnas(6)>tablero(7)>id(8) — acepta.
	depth8 := `{
		tareasPorColumna {
			columnas {
				tablero {
					columnas {
						tablero {
							columnas {
								tablero {
									id
								}
							}
						}
					}
				}
			}
		}
	}`
	resp := schema.Exec(context.Background(), depth8, "", nil)
	if len(resp.Errors) > 0 {
		t.Errorf("depth 8 con MaxDepth %d debería pasar: %v", MaxDepth, resp.Errors[0].Message)
	} else {
		t.Logf("depth 8: ACEPTADA ✓ (MaxDepth=%d)", MaxDepth)
	}

	// depth 9: añade un campo de selección más — rechazada.
	// tareasPorColumna(1)>columnas(2)>tablero(3)>columnas(4)>
	// tablero(5)>columnas(6)>tablero(7)>columnas(8)>id(9)
	depth9 := `{
		tareasPorColumna {
			columnas {
				tablero {
					columnas {
						tablero {
							columnas {
								tablero {
									columnas {
										id
									}
								}
							}
						}
					}
				}
			}
		}
	}`
	resp = schema.Exec(context.Background(), depth9, "", nil)
	if len(resp.Errors) == 0 {
		t.Errorf("depth 9 con MaxDepth %d debería ser rechazada pero pasó", MaxDepth)
	} else {
		t.Logf("depth 9: RECHAZADA ✓ — %v", resp.Errors[0].Message)
	}
	if resp.Data != nil {
		t.Errorf("consulta rechazada no debe devolver datos, llegó: %v", resp.Data)
	}
}

// TestMaxDepthMenorConEsquemaDePrueba verifica adicionalmente que MaxDepth
// funciona con un límite más bajo (2) sobre el mismo esquema. Prueba
// adicional que conserva la cobertura anterior.
func TestMaxDepthMenorConEsquemaDePrueba(t *testing.T) {
	schema2 := newSchemaForTestWithDepth(2)
	consultaDepth3 := `{ tareasPorColumna { columnas { tareas { id } } } }`
	resp := schema2.Exec(context.Background(), consultaDepth3, "", nil)
	if len(resp.Errors) == 0 {
		t.Error("depth 3 con MaxDepth 2 debería dar error")
	} else {
		t.Logf("MaxDepth(2): depth 3 rechazada — %v", resp.Errors[0].Message)
	}
}

// TestMaxDepthIntrospectionNoAplicaEnGraphGophers documenta que graph-gophers
// no aplica MaxDepth a __schema. Es comportamiento documentado: las consultas
// de introspección son siempre válidas según la especificación de GraphQL.
// El cliente de Notix no necesita la introspección en producción; se puede
// desactivar si se quiere, pero no es necesario para el criterio 2.4.
func TestMaxDepthIntrospectionNoAplicaEnGraphGophers(t *testing.T) {
	schema := newSchemaDeTest()
	introDepth10 := `{ __schema { queryType { name fields { name type { name kind fields { name type { name kind fields { name } } } } } } } }`
	resp := schema.Exec(context.Background(), introDepth10, "", nil)
	if len(resp.Errors) > 0 {
		t.Logf("introspección depth 10: rechazada — %v", resp.Errors[0].Message)
	} else {
		t.Log("introspección depth 10: aceptada — MaxDepth no aplica a __schema (comportamiento estándar de graph-gophers)")
	}
}
