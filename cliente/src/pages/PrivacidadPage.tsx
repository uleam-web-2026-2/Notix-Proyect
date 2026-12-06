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
          El asistente envía al proveedor configurado (Google Gemini o Groq, no a ambos) la frase que escribes y los nombres de los tableros y columnas disponibles, para sugerir dónde crear la tarea. No envía tu nombre, correo ni identificador de cuenta. Evita incluir información personal o confidencial en la frase y en los nombres de tableros y columnas.
        </p>
        <p style={{ color: '#475569', lineHeight: '1.6' }}>
          El uso del texto depende del proveedor y del tipo de servicio activo. Para Gemini API sin pago, Google indica que puede usar las entradas y respuestas para mejorar sus productos y tecnologías de aprendizaje automático, y que revisores humanos pueden procesarlas. En sus servicios pagados, Google indica que no usa las entradas ni respuestas para mejorar sus productos. Consulta los{' '}
          <a href="https://ai.google.dev/gemini-api/terms" target="_blank" rel="noreferrer">términos de Gemini API</a>.
        </p>
        <p style={{ color: '#475569', lineHeight: '1.6' }}>
          Para GroqCloud, el acuerdo vigente indica que Groq no usa entradas ni respuestas para entrenar o ajustar modelos salvo autorización o instrucción explícita. Puede acceder a ellas cuando sea necesario para prestar el servicio, seguir tus instrucciones o permisos, cumplir la ley, asegurar el funcionamiento fiable o comprobar el cumplimiento de su política de uso. También pueden aplicar los términos del modelo elegido. Consulta el{' '}
          <a href="https://console.groq.com/docs/legal/services-agreement" target="_blank" rel="noreferrer">acuerdo de GroqCloud</a>.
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
