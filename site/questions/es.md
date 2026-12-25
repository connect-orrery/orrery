# Preguntas y respuestas

Respuestas breves a lo que la gente pregunta sobre usar un solo PC en todas las pantallas.

## En la TV

### ¿Cómo juego en la TV a los juegos de Steam de mi PC?

Transmite el PC a la TV. Los juegos se quedan en el PC y se ejecutan allí. La TV solo muestra la imagen, así que no necesita consola ni juegos propios.

1. Instala Orrery en tu PC con Windows.
2. Instala la app gratuita Moonlight desde la tienda de apps de la TV.
3. En Orrery, elige **Añadir un dispositivo** e introduce los 4 dígitos que muestra la TV.
4. Elige la resolución en los ajustes de Moonlight. En Android TV y Google TV viene en 720p.
5. Elige Steam en Moonlight. Steam se abre en modo Big Picture, y un mando conectado a la TV lo controla.

Steam tiene que estar instalado en el PC.

### ¿Qué televisores sirven?

Android TV, Google TV y Apple TV, con la app Moonlight de su tienda. Un dispositivo Google TV o un Apple TV la lleva a cualquier otra TV con HDMI.

### ¿La transmisión es lo bastante rápida para jugar?

Para la mayoría de los juegos, sí. Una tarjeta gráfica reciente prepara un fotograma en pocos milisegundos, y una buena red doméstica añade poco. Lo que más ayuda son dos cosas: conectar el PC al router por cable y activar el modo de juego de la TV. Para los shooters competitivos, una pantalla junto al PC sigue siendo la mejor opción.

### ¿Qué hago si la imagen va a tirones?

Abre el dispositivo en Orrery y elige **Averiguar**. Orrery revisa la última transmisión y te dice si fue lento el PC, la red o el dispositivo, y qué cambiar. La causa más frecuente es el Wi-Fi: conecta el PC por cable o pasa el dispositivo al Wi-Fi de 5 GHz.

Orrery también ayuda por su cuenta. Si la red pierde datos, envía datos extra para repararlos mientras sigues viendo. Si la imagen se queda parada porque la red es demasiado lenta, vuelve a conectarte: Orrery enviará menos.

## Otras pantallas, otros lugares

### ¿Puede una tableta o un portátil viejo ser un segundo monitor?

Sí. Instala Moonlight y añade el dispositivo en Orrery. Windows lo trata como un monitor más junto al tuyo, sin cable. Las ventanas nuevas se abren en él. Si prefieres que se abran en el PC, abre el dispositivo en Orrery y desactiva **Usarlo como pantalla principal**.

### ¿Cómo uso el PC de casa desde otro lugar?

Elige **En casa y fuera** al instalar Orrery, o actívalo después en los ajustes. Tus dispositivos llegan al PC por Tailscale, una red privada cifrada. No abres ningún puerto del router. En el PC, Tailscale viene con Orrery. En cada dispositivo instalas su aplicación gratuita. Inicias sesión una vez en ambos.

El PC tiene que estar encendido y no en suspensión. Orrery puede mantenerlo activo, pero no puede reactivar un PC suspendido.

Si Windows se reinicia solo para actualizarse, el PC vuelve a tu red privada antes de que nadie inicie sesión. Orrery se encarga de eso al conectar el PC a Tailscale. Inicia la transmisión, inicia sesión en Windows y la página de Orrery en tu móvil también volverá a funcionar.

### ¿Funciona con un iPhone de China continental?

Sí. En casa funciona como cualquier otro iPhone. Su App Store no tiene Tailscale, así que fuera de casa Orrery usa AmneziaWG, una aplicación gratuita que sí está allí. Abre el iPhone en Orrery, prepáralo para usarlo fuera y escanea el código. Cuando salgas de casa, activa AmneziaWG.

Para esto, tu router abre un puerto que solo responde a los móviles que han escaneado un código. Algunas conexiones a internet no dejan entrar a nadie desde fuera. Orrery lo comprueba y te lo dice enseguida. Si tu casa recibe una dirección de internet nueva, Orrery te pide que escanees otro código.

Solo lo necesitan estos iPhone. Las teles, los móviles Android y los ordenadores usan Tailscale, y las dos cosas funcionan a la vez.

### ¿Funciona con una VPN o un programa de proxy activado?

En el PC, sí. Aunque un programa de proxy se haga cargo de todas las conexiones, lo que suele llamarse modo TUN, la imagen va directa a tus dispositivos. Si instalaste Tailscale por tu cuenta, añade antes una regla en el programa de proxy que deje a **tailscaled.exe** conectarse directamente. Algunas VPN no dejan pasar nada por fuera de ellas. Entonces la imagen va por la VPN y tarda más.

Un móvil solo puede tener una VPN activada a la vez. En casa no necesitas ninguna. Fuera de casa, desactiva la otra mientras ves la imagen y activa Tailscale o AmneziaWG.

### ¿Puede un amigo usar mi PC en su TV?

Sí. Comparte el PC con su propia cuenta de Tailscale. Así llega a este PC y a ninguno de tus otros dispositivos. Orrery muestra los pasos. Permite a su TV solo un mando y elige el día en que termina el acceso.

### ¿Puede mi móvil ser el teclado y el ratón del PC?

Sí. Permítelo una vez en Orrery en el PC. La página de Orrery en el móvil tiene entonces panel táctil, teclado y dictado, muy útil cuando la imagen del PC está en la TV. El PC muestra quién lo controla y puede pararlo en cualquier momento.

## Una TV lenta, y la IA

### ¿Por qué va lento mi Google TV y qué ayuda?

Muchas TV tienen poca memoria, y las apps que traen de fábrica se inician solas y la llenan. Lo que más ayuda es desactivar las que nunca usas. También ayudan reiniciar y liberar almacenamiento.

Orrery lee la memoria, el almacenamiento y las apps de la TV, y tu IA te explica de cuáles puedes prescindir.

### ¿Cómo limpio un Google TV con IA?

1. Activa la depuración USB en la TV. Orrery te muestra dónde está.
2. Abre la TV en Orrery, elige **Conectar** y acepta la pregunta en la TV.
3. Instala el complemento **Limpiar una tele** y elige **Dárselo a tu IA**.
4. Dile a tu IA para qué usas la TV. Te explica todas las demás apps y pide a Orrery que desactive las prescindibles.
5. Aprueba la petición en Orrery. Muestra los nombres exactos, como máximo 10 a la vez.

Después de cada ronda, tu IA comprueba que la pantalla de inicio y el teclado siguen funcionando. Cuando termines, vuelve a desactivar la depuración USB.

### ¿Puedo quitar los anuncios de la pantalla de inicio de la TV?

En muchas TV, sí. Instala el complemento **Pantalla de inicio tranquila** y elige **Dárselo a tu IA**. Tu IA te propone pantallas de inicio de la Play Store de la propia TV. Instalas la que te guste y Orrery cambia a ella.

También desaparecen las recomendaciones y, en un Google TV, el panel de ajustes rápidos. Si los echas de menos, un solo paso recupera la pantalla anterior. Algunos fabricantes no permiten otra pantalla de inicio. En ese caso todo se queda como estaba.

### ¿Puede estropear mi TV?

Cada paso se puede deshacer. Las apps se desactivan, no se borran, y Orrery puede volver a activar cada una. La TV no se rootea. Orrery se niega a desactivar lo que la TV necesita, como la pantalla de inicio y el teclado, y nada cambia antes de que lo apruebes.

### ¿Qué IA puedo usar?

Cualquier agente de IA que funcione en tu PC y pueda ejecutar comandos en él, o que sea compatible con el Model Context Protocol (MCP). Por ejemplo:

- **Claude Code**, de Anthropic.
- **Codex**, de OpenAI, la empresa de ChatGPT. Puedes iniciar sesión con tu cuenta de ChatGPT.
- **Cursor**, un editor de código con un agente de IA integrado.
- **DeepSeek** y otros modelos, a través de un agente que funcione con ellos. La documentación de DeepSeek explica cómo usarlo en Claude Code.

Un chat en el navegador no basta, porque no llega a los programas de tu PC.

El agente se ejecuta con tu propia cuenta. Orrery no contiene ninguna IA ni envía nada a ninguna.

## Cómo elegir

### ¿En qué se diferencia Orrery de Moonlight y Sunshine?

Se apoya en ellos. Moonlight es la app de cada pantalla. Vibepollo, pariente de Sunshine, es el motor en el PC. Orrery los configura y añade lo que falta para toda una casa: permisos y fechas de fin para cada dispositivo, una página para el móvil, la conexión desde otros lugares, un diagnóstico de transmisiones lentas y complementos para tu IA.

Si te gusta configurar Sunshine a mano y tienes una sola pantalla, no necesitas Orrery.

### ¿Orrery, Steam Link, Parsec o Escritorio remoto de Chrome?

Depende de la pantalla y de lo que hagas en ella.

| | Orrery | Steam Link | Parsec | Escritorio remoto de Chrome |
| --- | --- | --- | --- | --- |
| App para TV | Android TV, Google TV, Apple TV | Android TV, Apple TV | ninguna | ninguna |
| App para iPhone y iPad | sí | sí | ninguna | sí |
| Funciona en el navegador | no | no | sí | sí |
| Precio | gratis, código abierto | gratis | gratis para uso personal, más con suscripción | gratis |
| Ideal para | varias pantallas en casa y una IA que limpia la tele | solo juegos de Steam | trabajar desde otro ordenador | ayudar rápido en el ordenador de alguien |

Según las páginas de cada fabricante, diciembre de 2026.

### ¿Cuándo debería elegir otra cosa?

- Tu ordenador principal usa macOS o Linux. Por ahora Orrery solo funciona en Windows; más adelante podrían llegar otros sistemas.
- Quieres conectarte desde el navegador sin instalar una app.
- Necesitas pasar archivos o el portapapeles entre los ordenadores. Orrery lo deja fuera a propósito.

## Privacidad, precio y el PC

### ¿Pasa mi imagen por el servidor de otra persona?

En casa, no. Va del PC a la pantalla por tu propia red. Desde fuera, Tailscale conecta los dos directamente siempre que puede. Algunas redes no lo permiten, y la imagen pasa entonces por un servidor de Tailscale, cifrada, de modo que allí nadie puede verla. Orrery muestra cuál de los dos casos es. Orrery no tiene servidores, ni cuenta, ni telemetría.

### ¿Cuánto cuesta?

Nada. Orrery es de código abierto con la licencia Apache 2.0. Moonlight y Vibepollo también son gratuitos, y Tailscale tiene un plan gratuito para uso personal.

### ¿Qué PC necesito?

Windows 10 u 11 en un procesador Intel o AMD de 64 bits y una tarjeta gráfica con codificador de vídeo, que tienen casi todas las de los últimos diez años. La edición Home de Windows sirve. Una RTX 3060 basta para 4K a 120 fotogramas por segundo, y una GTX 1060 para 4K a 60. Un PC con procesador ARM, como un Snapdragon, todavía no puede transmitir.

### Ya uso Sunshine, Apollo o Vibepollo. ¿Qué pasa con él?

Orrery funciona con Vibepollo, que está basado en los otros dos. Si tienes Vibepollo, Orrery lo conserva, con todos los dispositivos emparejados. Solo cambia una cosa: Orrery sustituye el inicio de sesión de su página de ajustes, porque ahora todo se ajusta en Orrery.

Si tienes Sunshine o Apollo, OrrerySetup te pregunta y después pone Vibepollo en su lugar. Tus ajustes se conservan y tus dispositivos se conectan como antes, sin emparejarlos de nuevo.

### ¿Cómo me paso a un PC nuevo?

Instala Orrery en el PC nuevo y añade allí tus dispositivos. Son unos 3 minutos por dispositivo y no hay que copiar nada. La página de Orrery en tu móvil también cambia de dirección: la encuentras en el PC nuevo, en **Ajustes**, **En tu móvil**.

Si un complemento desactivó aplicaciones en tu tele, vuelve a activarlas antes desde el PC antiguo, porque el nuevo no sabe nada de ellas. Después, desinstala Orrery del PC antiguo.

### ¿Cómo lo desinstalo?

En Windows, abre **Configuración > Aplicaciones** y quita Orrery. Así también se deshacen sus cambios en el motor de transmisión. Orrery te pregunta si quieres quitar también el motor en sí, Vibepollo. Si lo conservas, los dispositivos que añadiste podrán seguir conectándose. El Tailscale que venía con Orrery también se quita. Si instalaste Tailscale por tu cuenta, se queda.

Si un complemento desactivó aplicaciones en tu tele, vuelve a activarlas antes en Orrery.

Si sigues usando Vibepollo sin Orrery, su página de ajustes necesita un usuario nuevo. Abre PowerShell como administrador, ejecuta **& "C:\Program Files\Apollo\sunshine.exe" --creds NAME PASSWORD** con el nombre y la contraseña que quieras y reinicia el PC.

### Una ventana azul de Windows detiene OrrerySetup. ¿Es seguro?

Windows muestra esa ventana con programas que todavía ha descargado poca gente. Orrery es uno de ellos y no está firmado con un certificado de pago. Elige **Más información** y luego **Ejecutar de todas formas**. Si antes el navegador retiene la descarga, dile que conserve el archivo.

Hazlo solo con un archivo de este sitio web o de la página de Orrery en GitHub. GitHub lo compila a partir del código fuente público, y [puedes comprobar que tu copia es auténtica](https://github.com/connect-orrery/orrery/blob/main/SECURITY.md#verify-a-download).
