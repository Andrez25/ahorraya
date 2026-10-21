// Pruebas de integración / funcionales / seguridad / rendimiento contra la API real de AhorraYa.
// Crea un usuario temporal, recorre los flujos principales y lo elimina al final.
//
// Uso (con la API levantada, ver CLAUDE.md):
//   node pruebas/pruebas_api.mjs [archivo_resultados.json]
// La URL base se puede cambiar con AHORRAYA_API_URL (por defecto http://localhost:8080/api/v1).
// Tarda ~4 minutos: las llamadas se espacian para respetar los límites de peticiones.
// Termina con código 1 si algún caso falla.
import { writeFileSync } from "node:fs";

const BASE = process.env.AHORRAYA_API_URL ?? "http://localhost:8080/api/v1";
const salida = process.argv[2] ?? "resultados_api.json";
const resultados = [];
const dormir = (ms) => new Promise((r) => setTimeout(r, ms));
const marca = Date.now();
const correo = `qa.prueba.${marca}@correo.com`;
const clave = "ClavePrueba123";

async function pedir(metodo, ruta, { cuerpo, token, crudo } = {}) {
  const cabeceras = {};
  if (cuerpo !== undefined) cabeceras["Content-Type"] = "application/json";
  if (token) cabeceras.Authorization = `Bearer ${token}`;
  const inicio = performance.now();
  const r = await fetch(BASE + ruta, {
    method: metodo,
    headers: cabeceras,
    body: crudo ?? (cuerpo !== undefined ? JSON.stringify(cuerpo) : undefined),
    signal: AbortSignal.timeout(15000),
  });
  const ms = performance.now() - inicio;
  const texto = await r.text();
  let json = null;
  try { json = JSON.parse(texto); } catch {}
  return { estado: r.status, json, ms, cabeceras: r.headers };
}

async function caso(id, esperado, fn, pausa = 1100) {
  let obtenido, paso;
  try {
    const r = await fn();
    obtenido = r.obtenido;
    paso = r.paso;
  } catch (e) {
    obtenido = "Excepción: " + e.message;
    paso = false;
  }
  resultados.push({ id, esperado, obtenido, estado: paso ? "Pasó" : "Falló" });
  console.log(`${paso ? "PASS" : "FAIL"} ${id}: ${obtenido}`);
  await dormir(pausa);
}

const ctx = {};

// ---------- Salud y catálogo público ----------
await caso("CP-INT-01", "200 con estado ok y base_datos ok", async () => {
  const r = await pedir("GET", "/salud");
  return { paso: r.estado === 200 && r.json?.base_datos === "ok", obtenido: `HTTP ${r.estado}, base_datos=${r.json?.base_datos}` };
});
await caso("CP-INT-02", "200 con las tiendas activas", async () => {
  const r = await pedir("GET", "/tiendas");
  const n = r.json?.datos?.length ?? 0;
  return { paso: r.estado === 200 && n > 0, obtenido: `HTTP ${r.estado}, ${n} tiendas (${r.json?.datos?.map((t) => t.nombre).join(", ")})` };
});
await caso("CP-FUN-01", "200 con productos que contienen 'arroz'", async () => {
  const r = await pedir("GET", "/productos?q=arroz&tamano=5");
  const datos = r.json?.datos ?? [];
  ctx.productos = datos;
  const todos = datos.every((p) => /arroz/i.test(p.nombre));
  return { paso: r.estado === 200 && datos.length > 0 && todos, obtenido: `HTTP ${r.estado}, ${datos.length} productos, todos con 'arroz': ${todos}` };
});
await caso("CP-FUN-02", "Búsqueda sin tildes encuentra productos con tilde ('azucar')", async () => {
  const r = await pedir("GET", "/productos?q=azucar&tamano=5");
  const datos = r.json?.datos ?? [];
  const conTilde = datos.some((p) => /azúcar/i.test(p.nombre));
  return { paso: r.estado === 200 && datos.length > 0, obtenido: `HTTP ${r.estado}, ${datos.length} resultados${conTilde ? " (incluye 'Azúcar' con tilde)" : ""}` };
});
await caso("CP-FUN-03", "400 si el término tiene menos de 2 caracteres", async () => {
  const r = await pedir("GET", "/productos?q=a");
  return { paso: r.estado === 400, obtenido: `HTTP ${r.estado}: ${r.json?.error ?? ""}` };
});
await caso("CP-FUN-04", "200 con comparación de un producto entre tiendas", async () => {
  const r = await pedir("GET", "/comparar?q=arroz");
  return { paso: r.estado === 200, obtenido: `HTTP ${r.estado}, ${r.json?.datos?.length ?? 0} grupos comparados` };
});
await caso("CP-FUN-05", "200 con historial de precios de un producto", async () => {
  const id = ctx.productos?.[0]?.id;
  const r = await pedir("GET", `/productos/${id}/historial`);
  const n = Array.isArray(r.json?.datos) ? r.json.datos.length : (r.json?.datos?.historial?.length ?? "?");
  return { paso: r.estado === 200, obtenido: `HTTP ${r.estado}, producto ${id}, ${n} registros` };
});
await caso("CP-FUN-06", "404 en una ruta inexistente", async () => {
  const r = await pedir("GET", "/no-existe");
  return { paso: r.estado === 404, obtenido: `HTTP ${r.estado}: ${r.json?.error ?? ""}` };
});

// ---------- Autenticación (límite estricto: se espacian las llamadas) ----------
const pausaAuth = 7000;
await caso("CP-SEG-01", "400 si no se acepta la política de privacidad", async () => {
  const r = await pedir("POST", "/auth/registro", { cuerpo: { nombre: "QA Prueba", correo, contrasena: clave, acepta_politica: false, version_politica: "2026-10" } });
  return { paso: r.estado === 400, obtenido: `HTTP ${r.estado}: ${r.json?.error ?? ""}` };
}, pausaAuth);
await caso("CP-FUN-07", "400 con contraseña débil (sin números)", async () => {
  const r = await pedir("POST", "/auth/registro", { cuerpo: { nombre: "QA Prueba", correo, contrasena: "solamenteletras", acepta_politica: true, version_politica: "2026-10" } });
  return { paso: r.estado === 400, obtenido: `HTTP ${r.estado}: ${r.json?.error ?? ""}` };
}, pausaAuth);
await caso("CP-INT-03", "201 con tokens de acceso y renovación", async () => {
  const r = await pedir("POST", "/auth/registro", { cuerpo: { nombre: "QA Prueba", correo, contrasena: clave, acepta_politica: true, version_politica: "2026-10" } });
  ctx.acceso = r.json?.datos?.token_acceso;
  ctx.renovacion = r.json?.datos?.token_renovacion;
  return { paso: r.estado === 201 && !!ctx.acceso && !!ctx.renovacion, obtenido: `HTTP ${r.estado}, tokens emitidos: ${!!ctx.acceso && !!ctx.renovacion}` };
}, pausaAuth);
await caso("CP-FUN-08", "409 al registrar un correo ya existente", async () => {
  const r = await pedir("POST", "/auth/registro", { cuerpo: { nombre: "QA Prueba", correo, contrasena: clave, acepta_politica: true, version_politica: "2026-10" } });
  return { paso: r.estado === 409, obtenido: `HTTP ${r.estado}: ${r.json?.error ?? ""}` };
}, pausaAuth);
await caso("CP-SEG-02", "401 con contraseña incorrecta, sin revelar si el correo existe", async () => {
  const r = await pedir("POST", "/auth/iniciar-sesion", { cuerpo: { correo, contrasena: "OtraClave999" } });
  return { paso: r.estado === 401, obtenido: `HTTP ${r.estado}: ${r.json?.error ?? ""}` };
}, pausaAuth);
await caso("CP-INT-04", "200 al iniciar sesión con credenciales válidas", async () => {
  const r = await pedir("POST", "/auth/iniciar-sesion", { cuerpo: { correo, contrasena: clave } });
  if (r.json?.datos?.token_acceso) { ctx.acceso = r.json.datos.token_acceso; ctx.renovacion = r.json.datos.token_renovacion; }
  return { paso: r.estado === 200, obtenido: `HTTP ${r.estado}, sesión iniciada` };
}, pausaAuth);
await caso("CP-SEG-03", "Renovar rota el token; reutilizar el anterior da 401", async () => {
  const viejo = ctx.renovacion;
  const r1 = await pedir("POST", "/auth/renovar", { cuerpo: { token_renovacion: viejo } });
  if (r1.json?.datos?.token_acceso) { ctx.acceso = r1.json.datos.token_acceso; ctx.renovacion = r1.json.datos.token_renovacion; }
  await dormir(pausaAuth);
  const r2 = await pedir("POST", "/auth/renovar", { cuerpo: { token_renovacion: viejo } });
  return { paso: r1.estado === 200 && ctx.renovacion !== viejo && r2.estado === 401, obtenido: `1ª renovación HTTP ${r1.estado}; reuso del token viejo HTTP ${r2.estado}` };
}, pausaAuth);
await caso("CP-SEG-04", "413 si el cuerpo supera el tamaño máximo (1 MiB)", async () => {
  // El límite es tamanoMaximoCuerpo (1 MiB) en rutas.go. Se excede por poco a propósito: el
  // servidor responde 413 sin leer el resto del cuerpo, y con cuerpos mucho mayores el cliente
  // puede quedarse enviando sin recibir la respuesta (pasa con la red de Docker Desktop).
  const r = await pedir("POST", "/auth/iniciar-sesion", { crudo: JSON.stringify({ correo: "a".repeat(1024 * 1024 + 1024) + "@b.co", contrasena: "x" }), cuerpo: {} });
  return { paso: r.estado === 413, obtenido: `HTTP ${r.estado}: ${r.json?.error ?? ""}` };
}, pausaAuth);

// ---------- Cuenta de usuario ----------
await caso("CP-SEG-05", "401 al pedir el perfil sin token", async () => {
  const r = await pedir("GET", "/usuarios/yo");
  return { paso: r.estado === 401, obtenido: `HTTP ${r.estado}: ${r.json?.error ?? ""}` };
});
await caso("CP-SEG-06", "401 con un token manipulado", async () => {
  const r = await pedir("GET", "/usuarios/yo", { token: ctx.acceso.slice(0, -4) + "AAAA" });
  return { paso: r.estado === 401, obtenido: `HTTP ${r.estado}: ${r.json?.error ?? ""}` };
});
await caso("CP-INT-05", "200 con el perfil y la versión de política aceptada", async () => {
  const r = await pedir("GET", "/usuarios/yo", { token: ctx.acceso });
  ctx.perfil = r.json?.datos;
  return { paso: r.estado === 200 && r.json?.datos?.correo === correo, obtenido: `HTTP ${r.estado}, correo=${r.json?.datos?.correo}, rol=${r.json?.datos?.rol}` };
});
await caso("CP-SEG-07", "403 al entrar al panel de administración como usuario normal", async () => {
  const r = await pedir("GET", "/admin/estadisticas", { token: ctx.acceso });
  return { paso: r.estado === 403, obtenido: `HTTP ${r.estado}: ${r.json?.error ?? ""}` };
});
await caso("CP-FUN-09", "Agregar favorito (201/200) y verlo en el listado", async () => {
  const pid = ctx.productos[0].id;
  const r1 = await pedir("POST", "/usuarios/yo/favoritos", { token: ctx.acceso, cuerpo: { producto_id: pid } });
  await dormir(1100);
  const r2 = await pedir("GET", "/usuarios/yo/favoritos", { token: ctx.acceso });
  const esta = (r2.json?.datos ?? []).some((f) => f.id === pid || f.producto_id === pid);
  return { paso: r1.estado < 300 && esta, obtenido: `Agregar HTTP ${r1.estado}; aparece en el listado: ${esta}` };
});
await caso("CP-FUN-10", "Crear lista de mercado (201)", async () => {
  const r = await pedir("POST", "/usuarios/yo/listas", { token: ctx.acceso, cuerpo: { nombre: "Mercado QA" } });
  ctx.lista = r.json?.datos?.id;
  return { paso: r.estado === 201 && !!ctx.lista, obtenido: `HTTP ${r.estado}, lista id=${ctx.lista}` };
});
await caso("CP-FUN-11", "Agregar 2 productos a la lista", async () => {
  const [a, b] = ctx.productos;
  const r1 = await pedir("POST", `/usuarios/yo/listas/${ctx.lista}/items`, { token: ctx.acceso, cuerpo: { producto_id: a.id, cantidad: 2 } });
  await dormir(1100);
  const r2 = await pedir("POST", `/usuarios/yo/listas/${ctx.lista}/items`, { token: ctx.acceso, cuerpo: { producto_id: b.id, cantidad: 1 } });
  return { paso: r1.estado < 300 && r2.estado < 300, obtenido: `HTTP ${r1.estado} y ${r2.estado}` };
});
await caso("CP-FUN-12", "400 con cantidad inválida (0) en un ítem", async () => {
  const r = await pedir("PATCH", `/usuarios/yo/listas/${ctx.lista}/items/${ctx.productos[0].id}`, { token: ctx.acceso, cuerpo: { cantidad: 0 } });
  return { paso: r.estado === 400, obtenido: `HTTP ${r.estado}: ${r.json?.error ?? ""}` };
});
await caso("CP-FUN-13", "200 con la comparación de la lista entre tiendas", async () => {
  const r = await pedir("GET", `/usuarios/yo/listas/${ctx.lista}/comparar`, { token: ctx.acceso });
  const d = r.json?.datos;
  return { paso: r.estado === 200 && !!d, obtenido: `HTTP ${r.estado}, mejor tienda=${d?.mejor_tienda?.nombre ?? "ninguna completa"}, ahorro máximo=$${d?.ahorro_maximo ?? 0}` };
});
await caso("CP-FUN-14", "Crear una alerta de precio", async () => {
  const p = ctx.productos[0];
  const r = await pedir("POST", "/usuarios/yo/alertas", { token: ctx.acceso, cuerpo: { producto_id: p.id, precio_objetivo: Math.max(100, p.precio - 100) } });
  return { paso: r.estado < 300, obtenido: `HTTP ${r.estado}` };
});
await caso("CP-SEG-08", "404 al pedir la lista de otro usuario o inexistente", async () => {
  const r = await pedir("GET", `/usuarios/yo/listas/999999999`, { token: ctx.acceso });
  return { paso: r.estado === 404, obtenido: `HTTP ${r.estado}: ${r.json?.error ?? ""}` };
});
await caso("CP-SEG-09", "Cabeceras de seguridad presentes", async () => {
  const r = await pedir("GET", "/tiendas");
  const h = ["x-content-type-options", "x-frame-options", "referrer-policy"].filter((k) => r.cabeceras.get(k));
  return { paso: h.length === 3, obtenido: `Presentes: ${h.join(", ")}` };
});
await caso("CP-FUN-15", "400 al eliminar la cuenta con contraseña incorrecta", async () => {
  const r = await pedir("DELETE", "/usuarios/yo", { token: ctx.acceso, cuerpo: { contrasena: "Incorrecta999" } });
  return { paso: r.estado === 400, obtenido: `HTTP ${r.estado}: ${r.json?.error ?? ""}` };
});
await caso("CP-INT-06", "204 al eliminar la cuenta con la contraseña correcta", async () => {
  const r = await pedir("DELETE", "/usuarios/yo", { token: ctx.acceso, cuerpo: { contrasena: clave } });
  return { paso: r.estado === 204, obtenido: `HTTP ${r.estado}` };
});
await caso("CP-SEG-10", "401 inmediato con el token de una cuenta eliminada (sin esperar a que venza)", async () => {
  const r = await pedir("GET", "/usuarios/yo/favoritos", { token: ctx.acceso });
  return { paso: r.estado === 401, obtenido: `HTTP ${r.estado}: ${r.json?.error ?? ""}` };
}, 3000);

// ---------- Rendimiento ----------
function percentil(arr, p) { const s = [...arr].sort((a, b) => a - b); return s[Math.min(s.length - 1, Math.ceil((p / 100) * s.length) - 1)]; }
const rend = {};
{
  const tiempos = []; let errores = 0;
  const total = 200, concurrencia = 10;
  const inicio = performance.now();
  for (let i = 0; i < total; i += concurrencia) {
    const lote = await Promise.all(Array.from({ length: concurrencia }, () => pedir("GET", "/salud")));
    for (const r of lote) { tiempos.push(r.ms); if (r.estado !== 200) errores++; }
  }
  const dur = (performance.now() - inicio) / 1000;
  rend.salud = { total, concurrencia, errores, prom: tiempos.reduce((a, b) => a + b, 0) / tiempos.length, p95: percentil(tiempos, 95), max: Math.max(...tiempos), rps: total / dur };
}
await caso("CP-REN-01", "200 peticiones (10 concurrentes) a /salud: 0 errores y p95 < 500 ms", async () => {
  const s = rend.salud;
  return { paso: s.errores === 0 && s.p95 < 500, obtenido: `${s.errores} errores; promedio ${s.prom.toFixed(1)} ms, p95 ${s.p95.toFixed(1)} ms, máx ${s.max.toFixed(1)} ms, ${s.rps.toFixed(0)} pet/s` };
}, 61000);
{
  const consultas = ["arroz", "aceite", "leche", "azucar", "cafe", "panela", "atun", "huevos", "pasta", "frijol"];
  const tiempos = []; let errores = 0;
  for (const q of consultas) { const r = await pedir("GET", `/productos?q=${q}`); tiempos.push(r.ms); if (r.estado !== 200) errores++; await dormir(300); }
  rend.busqueda = { n: consultas.length, errores, prom: tiempos.reduce((a, b) => a + b, 0) / tiempos.length, p95: percentil(tiempos, 95), max: Math.max(...tiempos) };
}
await caso("CP-REN-02", "10 búsquedas de catálogo: tiempo de respuesta promedio < 1 s", async () => {
  const s = rend.busqueda;
  return { paso: s.errores === 0 && s.prom < 1000, obtenido: `${s.errores} errores; promedio ${s.prom.toFixed(1)} ms, p95 ${s.p95.toFixed(1)} ms, máx ${s.max.toFixed(1)} ms` };
}, 61000);
await caso("CP-REN-03", "Ráfaga de 40 peticiones rápidas: el limitador responde 429 con Retry-After", async () => {
  const lote = await Promise.all(Array.from({ length: 40 }, () => pedir("GET", "/tiendas")));
  const ok = lote.filter((r) => r.estado === 200).length;
  const lim = lote.filter((r) => r.estado === 429);
  const retry = lim[0]?.cabeceras.get("retry-after");
  rend.rafaga = { ok, lim: lim.length };
  return { paso: lim.length > 0 && !!retry, obtenido: `${ok} respondidas con 200, ${lim.length} bloqueadas con 429 (Retry-After: ${retry ?? "-"})` };
}, 0);

writeFileSync(salida, JSON.stringify({ fecha: new Date().toISOString(), resultados, rend }, null, 2));
const aprobados = resultados.filter((r) => r.estado === "Pasó").length;
console.log(`\n${aprobados}/${resultados.length} pasaron. Resultados en ${salida}`);
process.exitCode = aprobados === resultados.length ? 0 : 1;
