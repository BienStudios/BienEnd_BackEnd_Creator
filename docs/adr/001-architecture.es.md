# ADR 001: Arquitectura Limpia, Mediator y DTOs Dinámicos para la TUI

## Estado

Aprobado

## Contexto

La herramienta `bienend_backend_creator` necesita interactuar con GitHub para listar versiones de repositorios externos, parsear dinámicamente archivos `.env.example` desconocidos de antemano, y ofrecer una interfaz interactiva (TUI) flexible tanto para CLI como para una futura GUI. El archivo `main.go` debe mantenerse desacoplado y puramente de inicialización.

## Decisión

Adoptamos una variante de Clean Architecture adaptada a Go, estructurada de la siguiente manera:

1. **Main Tonto:** Responsable únicamente de la inyección de dependencias y arranque del ciclo de vida.
2. **Patrón Mediator:** Para gestionar la comunicación asíncrona entre las capas de presentación (TUI) y los servicios de negocio sin acoplamiento directo.
3. **DTOs Dinámicos:** Mapeo en tiempo de ejecución de las variables extraídas de los `.env.example` remotos hacia estructuras de datos tipadas consumibles por la interfaz.
4. **Patrón MVC:** Separando la lógica de renderizado visual (View), el estado inmutable/mutable (Model) y los coordinadores de lógica (Controller/Service).

## Consecuencias

- **Positivas:** Altísima testabilidad, separación clara de responsabilidades, facilidad para añadir una GUI en el futuro reutilizando la misma capa de servicios y DTOs, y un diseño impecable para portafolio técnico.
- **Negativas:** Ligera sobreingeniería inicial en cuanto a cantidad de ficheros y abstracciones para una aplicación pequeña, justificada por la escalabilidad a largo plazo.
