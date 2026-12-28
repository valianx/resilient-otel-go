# Arquitectura y gobierno de datos

[sdk.go](../sdk.go) crea proveedores locales de trazas, métricas y logs. [http.go](../http.go) instrumenta las interacciones HTTP. [scrub.go](../scrub.go) limpia los datos antes de distribuir logs a la consola y OTLP.

## Señales y correlación

- TraceContext W3C conserva la decisión del padre. El muestreo por proporción se aplica a las raíces. B3 no interviene.
- La instrumentación usa operation con request, response o error, target con client o external y signal con log. Para operaciones manuales usa store o internal cuando corresponda. El SDK añade trace_id y span_id si el contexto es válido.
- http.requests.total cuenta interacciones, http.requests.active mide las que siguen en curso y http.request.duration observa milisegundos. No agregues IDs de usuario ni rutas dinámicas a las etiquetas.

## Límites del filtrado

Usa claves y mensajes fijos. El filtro recorre map[string]any y []any con profundidad máxima de ocho y presupuesto de 256 nodos. Redacta tipos desconocidos y valores sensibles. Los textos de más de 4096 bytes quedan ocultos. No pases consultas SQL, cuerpos, credenciales ni errores sin procesar. No hay garantía de detectar un secreto arbitrario en texto libre.

Las cabeceras de negocio y baggage viajan por el canal HTTP, fuera del filtrado de logs. Las señales de terceros también quedan fuera del alcance del SDK. Al cambiar estas reglas actualiza [las pruebas de redacción](../sdk_test.go) y [el receptor OTLP de prueba](../export_test.go).
