import { Link } from 'react-router-dom'

export default function PrivacidadPage() {
  return (
    <main style={{ maxWidth: '640px', margin: '0 auto', padding: '2rem 1rem' }}>
      <Link to="/" style={{ color: '#2563eb', fontSize: '0.875rem', marginBottom: '1.5rem', display: 'inline-block' }}>← Volver</Link>
      <h1 style={{ fontSize: '1.75rem', fontWeight: 700, marginBottom: '1.5rem' }}>Aviso de privacidad</h1>

      <section style={{ marginBottom: '1.5rem' }}>
        <h2 style={{ fontSize: '1.1rem', fontWeight: 600, marginBottom: '0.5rem' }}>Qué datos pedimos</h2>
        <p style={{ color: '#475569', lineHeight: '1.6' }}>
          Pedimos tu nombre, correo electrónico y contraseña para crear tu cuenta. No pedimos cédula ni ningún otro dato personal innecesario.
        </p>
      </section>

      <section style={{ marginBottom: '1.5rem' }}>
        <h2 style={{ fontSize: '1.1rem', fontWeight: 600, marginBottom: '0.5rem' }}>Para qué los usamos</h2>
        <p style={{ color: '#475569', lineHeight: '1.6' }}>
          Usamos tu correo para identificarte en la plataforma y enviarte notificaciones relacionadas con tu cuenta. No usamos tus datos con fines publicitarios.
        </p>
      </section>

      <section style={{ marginBottom: '1.5rem' }}>
        <h2 style={{ fontSize: '1.1rem', fontWeight: 600, marginBottom: '0.5rem' }}>Quién los ve</h2>
        <p style={{ color: '#475569', lineHeight: '1.6' }}>
          El equipo de Notix tiene acceso a tus datos de cuenta. Las personas que invites a un tablero pueden ver su contenido. Los proveedores de infraestructura alojan el servicio; Cloudflare Web Analytics procesa métricas de visitas y, si usas el asistente, el proveedor de inteligencia artificial recibe el texto de la frase que envías. No vendemos tu información ni enviamos tu nombre, correo o datos de cuenta al modelo.
        </p>
      </section>

      <section style={{ marginBottom: '1.5rem' }}>
        <h2 style={{ fontSize: '1.1rem', fontWeight: 600, marginBottom: '0.5rem' }}>Analítica</h2>
        <p style={{ color: '#475569', lineHeight: '1.6' }}>
          Usamos Cloudflare Web Analytics para medir el tráfico de la aplicación. Esta analítica no usa cookies y no recopila datos personales identificables.
        </p>
      </section>

      <section style={{ marginBottom: '1.5rem' }}>
        <h2 style={{ fontSize: '1.1rem', fontWeight: 600, marginBottom: '0.5rem' }}>Inteligencia artificial</h2>
        <p style={{ color: '#475569', lineHeight: '1.6' }}>
          Notix ofrece un asistente que usa modelos de inteligencia artificial (Google Gemini o Groq) para convertir frases en sugerencias de tareas. Las frases que escribas pasan por estos proveedores externos. No enviamos tu nombre, correo ni datos de cuenta al modelo.
        </p>
      </section>

      <section style={{ marginBottom: '1.5rem' }}>
        <h2 style={{ fontSize: '1.1rem', fontWeight: 600, marginBottom: '0.5rem' }}>Contacto</h2>
        <p style={{ color: '#475569', lineHeight: '1.6' }}>
          Aceptar ser contactado es opcional. Si marcas la casilla «¿Podemos escribirte para una pregunta corta sobre tu experiencia?» durante el registro, podemos enviarte un único correo para preguntarte cómo fue tu experiencia. Puedes negarte sin ningún efecto en tu cuenta. En Ecuador rige la Ley Orgánica de Protección de Datos Personales.
        </p>
      </section>

      <p style={{ marginTop: '2rem', fontSize: '0.8rem', color: '#94a3b8' }}>
        Para ejercer tus derechos de acceso, rectificación o supresión, escríbenos a través de la plataforma.
      </p>
    </main>
  )
}
