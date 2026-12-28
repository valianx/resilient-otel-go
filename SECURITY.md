# Seguridad

Para comunicar una vulnerabilidad, abre un [informe privado en GitHub](https://github.com/valianx/resilient-otel-go/security/advisories/new). Evita issues y PR públicos para estos casos.

Incluye el tag o SHA, versión de Go, plataforma, impacto y una reproducción mínima con datos ficticios. Nunca adjuntes credenciales, cuerpos reales, archivos de entorno ni trazas de clientes. Si ya se expuso una clave, revócala antes de compartir el informe.

Hasta el primer lanzamiento se revisan reportes sobre main. Indica si el dato aparece en consola, logs OTLP, spans o métricas. La biblioteca solo filtra sus propias señales y no puede detectar todos los datos personales en texto libre.
