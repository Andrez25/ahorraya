export default function ErrorInesperado() {
  return (
    <main className="mx-auto max-w-4xl px-5 pt-16">
      <h1 className="text-4xl font-semibold tracking-tight">Algo salió mal</h1>
      <p className="mt-4 max-w-md text-lg text-tinta-suave">
        Tuvimos un problema al mostrar esta página. Recárgala o vuelve al inicio e inténtalo de nuevo.
      </p>
      <div className="mt-8 flex gap-3">
        <button
          type="button"
          onClick={() => window.location.reload()}
          className="boton"
        >
          Recargar la página
        </button>
        <a href="/" className="boton-secundario">
          Ir al inicio
        </a>
      </div>
    </main>
  )
}
