# Pruebas con usuarios

## Guion de tareas

| Número | Tarea expresada en lenguaje del usuario |
|---|---|
| 1 |Cree una cuenta e inicie sesión |
| 2 |Cree un tablero con al menos una tarea |
| 3 |Actualice su plan a pro |

## Tabla de resultados

En cada tarea se registra el resultado permitido y el tiempo.

| Persona | Fecha | Perfil | Consentimiento | No es del curso | Tarea 1 | Tarea 2 | Tarea 3 | Dónde se trabó | SUS |
|---|---|---|---|---|---|---|---|---|---|
| P1 |5 de Diciembre |Estudiante de colegio, 13 años |Sí |Sí |Si, 1:30 |Si, 02:00  |Ayuda mínima para completar la tarjeta, 01:45 |Completó sus tareas correctamente |92,5 |
| P2 |5 de Diciembre |Abogada, 44 años |Sí |Sí |Si, 2:30 |Si, 3:00 |Con ayuda, 4:15 |No encontró el botón para actualizar su plan desde la pantalla de inicio |82,5 |
| P3 |5 de Diciembre |Estudiante Técnico, 26 años |Sí |Si |Si, 45:00 |Si, 1:30 |Si, 2:30 |Quiso eliminar un tablero extra que creó y no pudo |85 |
| P4 |5 de Diciembre |Licenciado, 27 años |Si |Si |Si, 1:40 |Si, 2:50 |Si, 3:00 |No encontró el botón para actualizar su plan desde la pantalla de inicio |95 |
| P5 |5 de Diciembre |Ama de casa, 46 años |Si |Si |Si, 2:00 |Si, 4:00 |Si, 2:20 |No está muy visible el botón de agregar miembros |82,5 |

## Tabla del SUS

| Persona | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 | Puntaje |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| P1 |4 |1 |5 |1 |4 |1 |5 |1 |4 |1 |92,5 |
| P2 |4 |2 |4 |1 |3 |2 |4 |1 |5 |1 |82,5 |
| P3 |3 |1 |4 |1 |3 |1 |4 |1 |5 |1 |85 |
| P4 |4 |1 |5 |1 |5 |1 |5 |1 |4 |1 |95 |
| P5 |4 |1 |4 |1 |4 |2 |4 |2 |5 |2 |82,5 |

## Tabla de problemas y cambios

| Problema | Lo vieron | Qué cambiamos | Commit | Captura antes / después |
|---|---|---|---|---|
|No hay botón de actualizar el plan en la pantalla de inicio |P2 y P4 |Colocamos el botón de Actualizar Plan a la pantalla de inicio |0d29df6 |![Botón Actualizar Plan V1](Botón%20Actualizar%20Plan%20V1.png) / ![Botón Actualizar Plan V2](Botón%20Actualizar%20Plan%20V2.png) |
|Falla al eliminar un tablero |P3 |Corregimos el error en la base de datos | |![Eliminar V1](Eliminar%20V1.png) /  |
|Botón de Agregar Miembros más visibles |P3 |Agregar botón más visible |0d29df6 |![Botón Miembros V1](Botón%20Miembros%20V1.png) / ![Botón Miembros V2](Botón%20Miembros%20V2.png) |
