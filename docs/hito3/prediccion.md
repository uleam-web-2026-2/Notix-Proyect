# Predicción del cambio anunciado

| Archivo que se prevé tocar | Por qué se prevé tocarlo |
|---|---|
| `internal/tableros/pago.go` | Incorporar los datos y estados necesarios para el pago en efectivo local, su vencimiento y la cancelación. |
| `internal/tableros/pagar.go` | Implementar las reglas del pago en efectivo, su vencimiento a las dos horas y el rechazo de una confirmación que llegue después de cancelar. |
| `internal/almacen/pagos.go` | Persistir los nuevos datos y aplicar las transiciones de forma condicional para evitar confirmar pagos vencidos o cancelados. |
| `internal/transporte/pagos.go` | Exponer y validar las solicitudes de pago y confirmación; responder con los códigos indicados para permisos, vencimiento y conflicto. |
| `internal/httpapi/router.go` | Registrar las rutas nuevas de pago o confirmación dentro de la API principal. |
| `internal/transporte/pagos_criterios_test.go` | Añadir pruebas `TestCriterio8...` y `TestCriterio9...` para el efectivo local y la cancelación con confirmación tardía, sin alterar pruebas que ya existen. |
