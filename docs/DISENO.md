# AhorraYa: sistema de diseño

Diseño pensado para que cualquier persona, sin experiencia con apps, pueda buscar, comparar y ahorrar en pocos pasos: fondo gris claro, tarjetas blancas con esquinas muy redondeadas, controles grandes en píldora, un solo color de acción y textos claros.

## Paleta (claro / oscuro)

| Uso | Claro | Oscuro |
|---|---|---|
| Fondo | `#f2f5f4` | `#0e1322` |
| Tarjetas y campos | `#ffffff` | `#182036` |
| Texto (azul noche) | `#16213b` | `#eef1f7` |
| Texto secundario | `#5b6478` | `#a8b0c2` |
| Línea fina | `#e3e8e6` | `#2a3350` |
| Borde de botones y campos | `#c9d1ce` | `#3a4566` |
| Amarillo marcador (acción y marca) | `#ffe04a` | `#ffe04a` |
| Tarjeta destacada (resumen) | `#16213b` | `#232d4a` |
| Verde del ahorro | `#0e7a50` | `#46e0a0` |
| Verde del ahorro sobre la tarjeta destacada | `#46e0a0` con texto `#0b2a1f` | igual |
| Rojo (errores y borrar) | `#c23b2e` | `#ff8a7a` |

- **Amarillo marcador:** botón "Buscar precios", "Ingresar"/"Mi cuenta", paso actual y la "Ya" del logo.
- **Tarjeta destacada azul noche:** responde de una vez la pregunta principal: "Donde sale más barato" en la búsqueda y en la comparación, y "Te recomendamos comprar todo en…" en la lista.
- **Verde:** solo para decir cuánto se ahorra. **Rojo:** solo errores y borrar la cuenta.
- Todo el texto cumple contraste mínimo de 4,5:1 en ambos modos.

## Accesibilidad y forma

- Botones principales y campos de 56 px de alto; botones chicos, píldoras y botones − / + de 44 px como mínimo, para tocarlos fácil con el dedo.
- Letra base de 17 px y botón **A+** arriba a la derecha que la agranda en toda la página (se recuerda la elección).
- Barra de pasos **1 · Busca → 2 · Compara → 3 · Ahorra** en el inicio, en la búsqueda y en la lista, para que la persona sepa en qué parte va.
- Navegación con texto, no solo iconos: menú arriba en computador (Buscar, Mi lista, Favoritos, Alertas) y barra fija abajo en celular con icono y nombre.
- Contorno de foco grueso para quien navega con teclado y enlace "Saltar al contenido".
- Tarjetas con esquinas de 28 px y sombra suave; filas de lista de 22 px; botones, campos y píldoras totalmente redondeados.
- Tipografía sin serifa del sistema (Inter si está instalada, si no Segoe UI o Roboto), sin cargar fuentes de internet.
- No se muestran fotos de productos. El porcentaje de ahorro ocupa su lugar.

## Dónde se cambia

Todos los colores y sombras están en `frontend/src/index.css` (variables `--papel`, `--superficie`, `--tinta`, `--ahorro`, `--alerta`, `--destacado` y, en `@theme`, `--color-marcador`). Cambiar el color de marca es cambiar esa línea.

Las clases reutilizables (`boton`, `boton-marcador`, `boton-secundario`, `boton-chico`, `campo`, `tarjeta`, `tarjeta-fila`, `tarjeta-destacada`, `pildora`, `pildora-ahorro`, `etiqueta-marcador`) están en el mismo archivo. Los componentes compartidos nuevos son `Pasos` (barra de pasos) y `AjustarLetra` (botón A+).

## Modo oscuro

Botón con la luna arriba a la derecha. Arranca en claro y recuerda la elección del usuario.
