# AhorraYa: sistema de diseño

Inspirado en la guía de estilo de la app Shop (fondo gris claro, tarjetas blancas flotantes con esquinas muy redondeadas, controles en píldora, un solo color de acción, tipografía apretada y sin negritas fuertes), con la **paleta propia de AhorraYa**.

## Paleta (claro / oscuro)

| Uso | Claro | Oscuro |
|---|---|---|
| Fondo | `#f2f5f4` | `#0d1324` |
| Tarjetas y campos | `#ffffff` | `#151d33` |
| Texto (azul noche) | `#16213b` | `#f1f3f8` |
| Texto secundario | `#5b6478` | `#a3adc2` |
| Línea fina | `#e3e8e6` | `#2a3552` |
| Amarillo marcador (acción y marca) | `#ffe04a` | `#ffe04a` |
| Verde del ahorro | `#0e7a50` | `#46e0a0` |
| Rojo (errores y borrar) | `#b42318` | `#ff8f85` |

- **Amarillo marcador:** botón principal, botón de buscar, "Ya" del logo y la etiqueta "Más barato". Es la identidad de AhorraYa: como un marcador sobre el precio más bajo.
- **Verde:** solo para decir cuánto se ahorra. **Rojo:** solo errores y borrar la cuenta.
- Todo el texto cumple contraste mínimo de 4,5:1 en ambos modos (el más justo es el verde sobre el fondo gris claro: 4,89:1).

## Forma

- Tarjetas con esquinas de 28 px y sombra suave de dos capas; filas de lista de 24 px; botones, campos y píldoras totalmente redondeados.
- Sin degradados ni adornos: la jerarquía sale del tamaño y del espaciado entre letras, no de negritas fuertes.
- Tipografía Inter (instalada en el proyecto, sin cargarla de internet).
- Navegación: riel de iconos a la izquierda en computador y barra flotante abajo en celular. Cada icono tiene nombre para lectores de pantalla.
- No se muestran fotos de productos. El porcentaje de ahorro ocupa su lugar. Si alguna tienda autoriza usar sus imágenes, entran en ese mismo espacio.

## Dónde se cambia

Todos los colores y sombras están en `frontend/src/index.css` (variables `--papel`, `--superficie`, `--tinta`, `--ahorro`, `--alerta` y, en `@theme`, `--color-marcador`). Cambiar el color de marca es cambiar esa línea.

Las clases reutilizables (`boton`, `boton-secundario`, `boton-chico`, `campo`, `tarjeta`, `tarjeta-fila`, `pildora`, `etiqueta-marcador`) están en el mismo archivo.

## Modo oscuro

Botón arriba a la derecha. Arranca siempre en claro y recuerda la elección del usuario.
