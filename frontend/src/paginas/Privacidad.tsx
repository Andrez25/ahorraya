import { Link } from 'react-router'
import { CORREO_CONTACTO, RESPONSABLE, UBICACION, VERSION_POLITICA, VIGENTE_DESDE } from '../lib/politica'

interface SeccionProps {
  titulo: string
  children: React.ReactNode
}

function Seccion({ titulo, children }: SeccionProps) {
  return (
    <section className="mt-10">
      <h2 className="text-2xl font-semibold">{titulo}</h2>
      <div className="mt-3 flex flex-col gap-3 leading-relaxed">{children}</div>
    </section>
  )
}

function Lista({ elementos }: { elementos: string[] }) {
  return (
    <ul className="list-disc space-y-1 pl-6">
      {elementos.map((elemento) => (
        <li key={elemento}>{elemento}</li>
      ))}
    </ul>
  )
}

export default function Privacidad() {
  return (
    <article className="max-w-2xl pt-10">
      <h1 className="text-4xl font-semibold tracking-tight">Política de tratamiento de datos personales</h1>
      <p className="mt-3 text-tinta-suave">
        Versión {VERSION_POLITICA} · Vigente desde el {VIGENTE_DESDE}
      </p>
      <p className="mt-6 leading-relaxed">
        AhorraYa es un proyecto académico que compara precios de supermercados. Esta política explica qué datos tuyos
        guardamos, para qué, por cuánto tiempo y cómo puedes ejercer tus derechos, de acuerdo con la Ley 1581 de 2012 y
        sus normas reglamentarias.
      </p>

      <Seccion titulo="1. Quién es el responsable">
        <p>
          {RESPONSABLE}, en {UBICACION}. Puedes escribirnos a <strong>{CORREO_CONTACTO}</strong>.
        </p>
      </Seccion>

      <Seccion titulo="2. Qué datos guardamos">
        <Lista
          elementos={[
            'De tu cuenta: nombre, correo electrónico y contraseña. La contraseña se guarda cifrada (Argon2id); nosotros no podemos verla.',
            'De lo que haces en la aplicación: tus favoritos, tus listas de mercado y tus alertas de precio.',
            'De seguridad: la fecha de tu último acceso, los intentos fallidos de ingreso, y la dirección IP y el navegador de cada sesión, para detectar accesos sospechosos.',
            'La fecha y la versión de esta política que aceptaste al registrarte.',
          ]}
        />
        <p>
          No pedimos datos sensibles, documento de identidad, datos de pago ni tu ubicación exacta. No navegar con una
          cuenta no nos da ningún dato personal: buscar y comparar precios no requiere registrarte.
        </p>
      </Seccion>

      <Seccion titulo="3. Para qué los usamos">
        <Lista
          elementos={[
            'Crear y mantener tu cuenta y mantener tu sesión iniciada de forma segura.',
            'Guardar tus favoritos, listas y alertas, y calcular dónde te sale más barata tu compra.',
            'Enviarte correos del servicio: el enlace para recuperar tu contraseña y los avisos de las alertas que tú creaste.',
            'Proteger la cuenta y el servicio frente a accesos no autorizados.',
          ]}
        />
        <p>No usamos tus datos para publicidad, no los vendemos y no los entregamos a terceros para sus propios fines.</p>
      </Seccion>

      <Seccion titulo="4. Cookies y almacenamiento en tu navegador">
        <p>
          No usamos cookies de seguimiento ni de publicidad. Para mantener tu sesión guardamos en el almacenamiento local
          de tu navegador un código de sesión, que es necesario para que la aplicación funcione y se borra cuando cierras
          sesión.
        </p>
      </Seccion>

      <Seccion titulo="5. Con quién se comparten">
        <p>
          Solo con los proveedores técnicos que nos prestan la infraestructura (alojamiento de la aplicación y envío de
          correos), que tratan los datos únicamente para prestarnos ese servicio. Podemos entregar información si una
          autoridad competente lo exige conforme a la ley.
        </p>
      </Seccion>

      <Seccion titulo="6. Cuánto tiempo los conservamos">
        <p>
          Mientras tengas tu cuenta. Cuando la eliminas, borramos tus datos personales, favoritos, listas, alertas y
          sesiones. Los enlaces de recuperación de contraseña vencen a los 30 minutos y solo sirven una vez.
        </p>
        <p>
          Los registros técnicos del servidor, que incluyen la dirección IP de las peticiones, se conservan por un
          tiempo limitado con fines de seguridad y no se usan para ningún otro propósito.
        </p>
      </Seccion>

      <Seccion titulo="7. Tus derechos">
        <p>Como titular de los datos tienes derecho a:</p>
        <Lista
          elementos={[
            'Conocer, actualizar y rectificar tus datos.',
            'Solicitar prueba de la autorización que nos diste.',
            'Ser informado del uso que damos a tus datos.',
            'Revocar la autorización y pedir que borremos tus datos.',
            'Acceder gratuitamente a tus datos personales.',
            'Presentar quejas ante la Superintendencia de Industria y Comercio.',
          ]}
        />
        <p>
          Puedes cambiar tu nombre y tu contraseña, y eliminar tu cuenta, tú mismo en{' '}
          <Link to="/cuenta" className="font-semibold underline underline-offset-2">
            Mi cuenta
          </Link>
          . Para cualquier otra consulta o reclamo escríbenos a {CORREO_CONTACTO}. Respondemos las consultas en máximo 10
          días hábiles y los reclamos en máximo 15 días hábiles.
        </p>
      </Seccion>

      <Seccion titulo="8. Cómo protegemos tus datos">
        <Lista
          elementos={[
            'Contraseñas cifradas con Argon2id.',
            'Sesiones de corta duración que se renuevan solas, y cierre de todas tus sesiones si detectamos que se reutiliza un código de renovación.',
            'Bloqueo temporal de la cuenta tras varios intentos fallidos de ingreso.',
            'Límites de uso para evitar abusos del servicio.',
          ]}
        />
      </Seccion>

      <Seccion titulo="9. Menores de edad">
        <p>AhorraYa no está dirigido a menores de 18 años y no recopilamos datos de menores a sabiendas.</p>
      </Seccion>

      <Seccion titulo="10. Cambios en esta política">
        <p>
          Si cambiamos esta política, publicaremos aquí la nueva versión con su fecha. La versión que aceptaste queda
          registrada junto a tu cuenta.
        </p>
      </Seccion>
    </article>
  )
}
