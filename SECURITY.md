# Política de seguridad

## Versiones compatibles

Las correcciones de seguridad se aplican a la versión principal actual. Antes de informar, compruebe si el problema se reproduce con la última versión publicada y, cuando sea posible, con la rama `main`.

## Comunicar una vulnerabilidad

No abra una incidencia pública ni una solicitud de extracción para una vulnerabilidad sin confirmar antes su alcance con el equipo mantenedor.

Use el sistema de [avisos privados de seguridad de GitHub](https://github.com/irilopa/DevDeck/security/advisories/new), si está disponible para el repositorio. Como alternativa, contacte de forma privada con la persona mantenedora indicada en [`packaging/nfpm.yaml`](packaging/nfpm.yaml).

Incluya, cuando sea pertinente:

- descripción del problema y superficie afectada;
- versión, sistema operativo y configuración de prueba;
- pasos mínimos para reproducirlo;
- impacto esperado;
- prueba de concepto limitada y no destructiva;
- posibles mitigaciones.

No incluya tokens, contraseñas, claves privadas ni datos personales. Si una prueba requiere material sensible, descríbalo sin adjuntarlo y acuerde un canal seguro de intercambio.

## Gestión del informe

El objetivo es:

1. acusar recibo del informe;
2. confirmar si es reproducible y determinar su impacto;
3. preparar y verificar una corrección;
4. publicar una versión corregida;
5. reconocer a la persona informante cuando lo solicite y sea seguro hacerlo.

Los plazos dependen de la gravedad, la complejidad y la disponibilidad del equipo mantenedor. Se solicita mantener el informe privado hasta que exista una corrección o se acuerde una divulgación coordinada.
