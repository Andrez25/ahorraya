# AhorraYa: decisiones legales y de seguridad

Documento de trabajo. Última actualización: 4 de octubre de 2026.

## 1. Criterios para incluir una tienda

Una tienda solo se consulta si cumple **todos** estos puntos:

1. Su `robots.txt` no restringe las rutas que consulta el scraper.
2. Sus términos y condiciones se leyeron y no prohíben la consulta automatizada del catálogo público.
3. No exige llaves ni sesión, y no se evade ningún bloqueo ni protección.
4. El scraper se identifica (`AhorraYaBot/1.0`), hace pausas entre peticiones y consulta una vez al día.
5. Si el sitio bloquea al scraper, se detiene (cortacircuitos) y no se insiste.
6. Ante cualquier duda, se excluye la tienda o se pide autorización por escrito.

## 2. Estado de cada tienda

| Tienda | Estado | Motivo |
|---|---|---|
| Jumbo | Activa | `robots.txt` revisado. Términos y condiciones leídos el 4 de oct. de 2026: son términos de venta y no contienen cláusulas sobre acceso automatizado. Autorización por solicitar (ver la tabla 3). |
| D1 | Activa | `robots.txt` revisado. **Términos y condiciones pendientes de lectura.** Autorización por solicitar (ver la tabla 3). |
| Éxito | Excluida | Bloquea las peticiones automáticas (respuesta 429 desde la primera). No se evadió el bloqueo. Autorización por solicitar (ver la tabla 3). |
| Olímpica | Excluida | Su `robots.txt` prohíbe las direcciones de paginación que usa el scraper. Autorización por solicitar (ver la tabla 3). |
| Alkosto | Excluida | No vende canasta familiar en línea. |
| Mas x Menos | No incluida | Su API no pide llave y su `robots.txt` está vacío, pero no se revisaron sus términos ni hay permiso. El adaptador existe pero no se instaló. Autorización por solicitar (ver la tabla 3). |
| Ara y otras | No evaluadas | Autorización por solicitar (ver la tabla 3). |

## 3. Solicitudes de autorización enviadas

| Tienda | Correo | Fecha de envío | Respuesta | Decisión |
|---|---|---|---|---|
| Jumbo (Cencosud) | Servicio.al.cliente@cencosud.com.co | | | |
| Grupo Éxito | servicioalclienteexito@grupo-exito.com | | | |
| D1 (Koba Colombia) | atencion.cliente@d1.com.co (verificar en d1.com.co) | | | |
| Mas x Menos | (por conseguir) | | | |
| Ara | (por conseguir) | | | |
| Olímpica | (por conseguir) | | | |

## 4. Sobre los precios

- El scraper no selecciona ciudad: trae el precio por defecto de la tienda en línea.
- Jumbo informa en sus términos que los precios de supermercado pueden variar según la ciudad y no siempre coinciden con los de la tienda física.
- El pie de página lo advierte: son precios de referencia y hay que confirmar el precio final en la tienda.
- AhorraYa no pide ubicación al usuario por ahora.

## 5. Datos personales (Ley 1581 de 2012)

- Datos guardados: nombre, correo, contraseña cifrada (Argon2id), favoritos, listas, alertas, último acceso, intentos fallidos, y la IP y el navegador de cada sesión.
- **Prueba de autorización:** al registrarse es obligatorio aceptar la política. La base guarda la versión (`2026-10`) y la fecha exacta de aceptación. Sin aceptar, el servidor rechaza el registro.
- **Derechos:** el titular puede cambiar su nombre y su contraseña, y **eliminar su cuenta** desde "Mi cuenta" (pide la contraseña). Se borran en cascada favoritos, listas, alertas y sesiones. El único administrador no puede eliminarse.
- Otras solicitudes se atienden por el correo de contacto de la política.
- Política publicada en `/privacidad`.

## 6. Seguridad técnica

- Contraseñas con Argon2id. Bloqueo de 15 minutos tras 5 intentos fallidos.
- Sesión: token de acceso de 15 minutos y de renovación de 7 días, que se rota en cada uso. Si se reutiliza uno ya usado, se cierran **todas** las sesiones. Un candado entre pestañas evita falsas alarmas.
- El rol de administrador y la existencia de la cuenta se verifican en la base de datos en cada petición, no solo en el token. Una cuenta eliminada pierde el acceso al instante.
- Límite de peticiones por IP, cabeceras de seguridad y límite de tamaño de las peticiones.
- React escapa el contenido por defecto, lo que reduce el riesgo de XSS.
- Pruebas automáticas: unitarias en Go y de extremo a extremo con navegador (registro, sesión, listas, administración, borrado de cuenta, revisión en celular).

## 7. Limitaciones conocidas

- El token de renovación se guarda en `localStorage`. Una cookie `httpOnly` sería más robusta frente a XSS y requiere cambios en el backend.
- Las cuentas creadas antes del 4 de oct. de 2026 (cuentas de prueba) no tienen registro de aceptación.
- Los productos de Mas x Menos no traen código de barras: no se emparejarían con otras tiendas.
- Cerrar sesión o cambiar la contraseña no invalida al instante un token de acceso ya emitido: este expira a los 15 minutos. El token de renovación sí se revoca de inmediato.

## 8. Pendiente antes de publicar

- [ ] Completar `CORREO_CONTACTO` en `frontend/src/lib/politica.ts`.
- [ ] Leer los términos y condiciones de D1.
- [ ] Enviar los correos de autorización y registrar las respuestas en la tabla 3.
- [ ] Revisar la política de privacidad con un instructor o asesor legal.
- [ ] Publicar con HTTPS y actualizar la política con los proveedores reales de alojamiento y correo.
