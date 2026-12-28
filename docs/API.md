# Configurar OpenTelemetry

Crea una instancia por servicio con `resilientotel.New(ctx, config)`. Conserva el SDK hasta que el servidor deje de aceptar solicitudes y termina con Shutdown. No reemplaza los proveedores globales.

| Campo de Config | Comportamiento |
|---|---|
| Service | Obligatorio si falta OTEL_SERVICE_NAME |
| Version, Environment | Etiquetas del recurso |
| Console | Destino io.Writer opcional de logs JSON |
| Export | Activa los tres exportadores OTLP gRPC. Usa OTEL_EXPORTER_OTLP_ENDPOINT |
| Sampling | Puntero a una fracción entre 0 y 1. Prevalece sobre OTEL_TRACES_SAMPLER_ARG. Por defecto 1 |
| Baggage | Desactivado inicialmente. Habilítalo solo con destinos de confianza |
| ExtraSensitive | Lista adicional de claves sensibles por subcadena normalizada |

OTEL_SDK_DISABLED=true impide exportar y muestrear, pero conserva la consola explícita. Las señales OTLP siguen las opciones del exportador de Go. No incluyas credenciales en el nombre del servicio ni en las etiquetas.

## Integración

- Middleware(handler) instrumenta el servidor y extrae TraceContext. Colócalo alrededor de las rutas que deban instrumentarse.
- Transport(next) envuelve un http.RoundTripper. Si next es nil usa el predeterminado. El span termina al llegar las cabeceras. El consumidor sigue siendo responsable del cuerpo.
- Log(ctx, level, msg, fields) usa el contexto activo. Los objetos y listas se serializan después del filtrado.
- Scrubber.Fields devuelve una copia filtrada. Ejecuta `go test -run ExampleScrubber_Fields -v` para probarlo.
- Shutdown(ctx) drena los proveedores una sola vez con el menor plazo entre el contexto y diez segundos. Comprueba el error devuelto.

Consulta [el ejemplo de composición](../testdata/joint_test.go) y [las instrucciones para ejecutarlo](../README.md#pruebas).
