<p align="center"><a href="https://connect-orrery.github.io/orrery/es/"><img src="../../docs/images/hero.svg" alt="Orrery"></a></p>
<h1 align="center">Orrery</h1>
<p align="center"><b>Tu PC en casa, tu escritorio contigo. Pantalla que tocas, pantalla que estrenas.</b><br>Donde estás tú, está tu Studio. Detrás de cada pantalla, tu mejor PC y tu IA.</p>
<h3 align="center"><a href="https://connect-orrery.github.io/orrery/es/">Visita la web →</a></h3>
<p align="center">
  <a href="../../README.md">English</a> ·
  <a href="README.zh.md">简体中文</a> ·
  <a href="README.zh-tw.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a> ·
  <a href="README.ko.md">한국어</a> ·
  <a href="README.de.md">Deutsch</a> ·
  <b>Español</b> ·
  <a href="README.fr.md">Français</a> ·
  <a href="README.pt.md">Português</a>
</p>
<p align="center">
  <a href="https://github.com/connect-orrery/orrery/releases/latest"><img src="https://img.shields.io/github/v/release/connect-orrery/orrery?color=d4a54a" alt="Release"></a>
  <a href="https://github.com/connect-orrery/orrery/actions/workflows/ci.yml"><img src="https://github.com/connect-orrery/orrery/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <img src="https://img.shields.io/badge/Windows-10%20%7C%2011-5fb3d9" alt="Windows 10 and 11">
  <a href="../../LICENSE"><img src="https://img.shields.io/badge/license-Apache%202.0-66717f" alt="License"></a>
</p>

Orrery lleva la imagen de tu PC, en directo, a la tele, la tableta, el portátil y el móvil. Tus juegos, tus archivos, la charla con tu IA: ábrelos en la pantalla que tengas delante.

El Studio PC es tu mejor ordenador con Windows. Como pantalla sirve casi cualquier cosa que ya tengas.

<p align="center"><img src="../../docs/images/screens.es.svg" alt="El Studio PC, con su imagen en pantallas en casa, en el teletrabajo, en otra casa y en un móvil"></p>

## Qué puedes hacer

| Ejemplo | Qué ocurre |
| --- | --- |
| **Noche de juegos en pantalla grande** | Abre Steam en la tele y ahí está toda tu biblioteca. Agarra un mando, siéntate y a jugar. |
| **Un segundo monitor, sin cables** | Pon una tableta junto a tu monitor y tu escritorio se ensancha. Un portátil viejo también sirve. |
| **De viaje, con el portátil ligero** | La tarjeta gráfica, los programas y los archivos te esperan en casa. Cuanto más ligero el portátil, mejor. |
| **Compártelo con un amigo** | Que juegue desde la tele de su casa. Dale solo el mando, y el domingo el acceso se acaba solo. |
| **Pregunta por qué la tele va lenta** | Tu IA revisa la memoria, el almacenamiento y las apps, y te dice qué la frena. |
| **[Quítale peso a tu Google TV](#limpieza-a-fondo-de-tu-google-tv-con-ia)** | La IA encuentra las apps de fábrica que nunca abres. Si dices que sí, las desactiva y libera la memoria que ocupaban. |

<img src="../../docs/images/home-light.es.webp" alt="La lista de dispositivos de Orrery">

## En casa o fuera, el mismo PC

Hasta 4K a 120 fotogramas por segundo, con HDR.

- **En casa, por tu red local (LAN).** Por Wi-Fi o cable, y nada sale de casa.
- **Fuera, por internet.** Cifrado por Tailscale, sin abrir ningún puerto del router. Los iPhone de China continental, donde la App Store no tiene Tailscale, usan AmneziaWG.
- **La pantalla que quieras.** El dispositivo es una pantalla más, y las del PC siguen encendidas. También puedes usar solo esta pantalla o ver lo mismo que en el PC. Al desconectar, el escritorio del PC queda como estaba.
- **Permisos para cada pantalla.** Solo ver, mando, táctil o control total, con fecha de fin si quieres.
- **Tu móvil es el mando a distancia.** Mira todos los dispositivos, bloquea el PC o usa el móvil como panel táctil y teclado.
- **Funciona con lo que ya tienes.** Android TV, Google TV, Apple TV, iOS, Android, Windows, macOS y Linux.

<p align="center">
  <img src="../../docs/images/device-light.es.webp" width="560" alt="La página de un dispositivo, con sus permisos y su modo de pantalla">
  <img src="../../docs/images/touchpad-light.es.webp" width="213" alt="El móvil como panel táctil y teclado">
</p>

<details>
<summary>Los permisos en detalle</summary>

| Permiso | Ver y abrir aplicaciones | Mando | Táctil y ratón | Teclado |
| --- | :-: | :-: | :-: | :-: |
| Solo ver | ✓ | – | – | – |
| Ver y usar un mando | ✓ | ✓ | – | – |
| Ver y tocar | ✓ | – | ✓ | – |
| Control total | ✓ | ✓ | ✓ | ✓ |

Ningún permiso da acceso al portapapeles, a la transferencia de archivos ni a comandos del servidor.

</details>

### ¿Es rápido?

Tu tarjeta gráfica codifica la imagen por hardware y la envía a la pantalla. Para llegar a 120 fotogramas por segundo, cada uno puede tardar 8,3 ms como máximo. En realidad, codificar uno en 4K solo lleva más o menos:

| Tarjeta gráfica | Un fotograma en 4K | Ideal para |
| --- | --- | --- |
| Serie RTX 40 | 3,4 ms | 4K a 120 fotogramas por segundo |
| RTX 3060 | 4–5 ms | 4K a 120 fotogramas por segundo |
| GTX 1060 | 7–8 ms | 4K a 60 o 1440p a 120 |

Dentro de una misma generación, una tarjeta barata es en esto casi tan rápida como la mejor. La red y la pantalla añaden cada una un poco de retraso. Y si la imagen va a tirones, Orrery te dice de quién es la culpa: del PC, de la red o del dispositivo. Ningún servidor guarda ni convierte la imagen por el camino.

## Tu IA llega más allá del PC

Tu IA vive en tu Studio PC y puedes hablarle desde cualquier pantalla. Con los complementos puede mirar dentro de otros dispositivos y hacer cambios en ellos. Android no necesita root, y nada cambia sin tu permiso.

Puede ser Claude Code, Codex, Cursor o cualquier otra IA compatible con MCP (Model Context Protocol).

### Complementos

Una tele, una tableta y un portátil tienen hardware y sistemas distintos. Cada complemento se escribe para uno de ellos, y por eso lo conoce por dentro.

Los tres primeros son para Android TV y Google TV: uno lee el hardware y el sistema, otro quita de en medio las aplicaciones que sobran y otro pone una pantalla de inicio sin anuncios. Les seguirán otras pantallas.

| Complemento | Plataforma | Uso |
| --- | --- | --- |
| [Informe de la tele](../../addons/android-tv/device-insight) | Android TV, Google TV | Lee el hardware, el software, las capacidades de vídeo y los ajustes |
| [Limpiar una tele](../../addons/android-tv/system-debloat) | Android TV, Google TV | Desactiva las aplicaciones que no hacen falta y las restaura |
| [Pantalla de inicio tranquila](../../addons/android-tv/home-screen) | Android TV, Google TV | Cambia la pantalla de inicio por una sin anuncios y puede recuperar la anterior |

Los complementos están abiertos a todo el mundo y a cualquier plataforma. [Escribe el tuyo](../../sdk/PROTOCOL.md) o [cuéntanos qué le falta a tu pantalla](https://github.com/connect-orrery/orrery/issues).

### Limpieza a fondo de tu Google TV con IA

Muchas teles salen de la caja llenas de apps que nunca pediste: tiendas, demos, versiones de prueba. Se abren solas y llenan la poca memoria que hay. Conecta la tele y dile al agente de IA de tu PC:

> Ayúdame a limpiar mi tele con Orrery.

O elige **Dárselo a tu IA** en Orrery.

1. **La IA echa un vistazo.** Cuánta memoria y almacenamiento quedan, y qué apps hay instaladas.
2. **Pregunta qué usas.** Esas se quedan. De las demás, te explica para qué sirve cada una y qué echarías de menos.
3. **Tú apruebas la lista.** Como mucho 10 apps por ronda, cada una con su nombre.
4. **Lo comprueba todo.** La pantalla de inicio, el teclado y el streaming tienen que funcionar antes de la siguiente ronda.

Al final quedan las apps que elegiste y memoria de sobra. Las demás solo están desactivadas, no borradas, y cualquiera puede volver.

<p align="center">
  <img src="../../docs/images/addons-light.es.webp" width="720" alt="El informe de una tele con poca memoria libre y el complemento que la limpia">
</p>
<p align="center">
  <img src="../../docs/images/approve-light.es.webp" width="720" alt="Un cambio que pide la IA, a la espera de aprobación">
</p>

## Cómo funciona

Solo abres Orrery. Se encarga de instalar lo demás, te avisa cuando hay actualizaciones y te guía con cada dispositivo que añades.

<p align="center"><img src="../../docs/images/parts.es.svg" alt="Orrery en el Studio PC une el motor de transmisión, tu IA, la red local, Tailscale y la app Moonlight de cada dispositivo"></p>

- [Vibepollo](https://github.com/Nonary/Vibepollo), el motor de transmisión del PC
- [Moonlight](https://moonlight-stream.org), la aplicación de cada dispositivo
- [Tailscale](https://tailscale.com), la conexión remota

## Instalación

Requisitos: Windows 10 u 11 en un procesador Intel o AMD de 64 bits y una tarjeta gráfica con codificador de vídeo por hardware. Por ahora solo funciona en Windows; más adelante podrían llegar otros sistemas.

1. Descarga `OrrerySetup.exe` de la [última versión](https://github.com/connect-orrery/orrery/releases/latest) y ejecútalo. Si aparece SmartScreen, elige **Más información** y luego **Ejecutar de todas formas**.
2. Sigue la configuración. Instala el motor de transmisión y, si quieres acceso remoto, Tailscale.
3. Elige **Añadir un dispositivo** y sigue los pasos para el tuyo.

> [!TIP]
> ¿Ya usas Sunshine, Apollo o Vibepollo? Tus dispositivos siguen emparejados. Orrery funciona con Vibepollo y lo pone en lugar de los otros dos.

### Que lo instale tu IA

Pégalo en Claude Code, Codex, Cursor o cualquier otra IA que pueda ejecutar comandos en tu PC.

```text
Ayúdame a instalar Orrery en este PC con Windows. Lee primero esta guía y síguela paso a paso. Antes de cada paso, dime qué hace.

https://connect-orrery.github.io/orrery/install.md
```

## Seguridad

Orrery no tiene cuentas ni telemetría. La exposición en la red, los permisos y cómo verificar una descarga se describen en [SECURITY.md](../../SECURITY.md).

## Contribuir

Los avisos de errores y las ideas son bienvenidos en [Issues](https://github.com/connect-orrery/orrery/issues); los complementos y las traducciones, como pull requests. Consulta [CONTRIBUTING.md](../../CONTRIBUTING.md).

## Licencia

[Apache License 2.0](../../LICENSE)

<p align="center"><a href="https://github.com/connect-orrery/orrery"><img src="../../docs/images/star.svg" width="44" alt=""></a><br>Si Orrery te ayuda, una estrella en GitHub ayuda a otros a encontrarlo.</p>
<p align="center"><a href="https://buymeacoffee.com/c6c6not"><img src="../../docs/images/coffee.svg" width="44" alt=""></a><br>Orrery es gratis y lo seguirá siendo. <a href="https://buymeacoffee.com/c6c6not">Invítame a un café, o a unos cuantos tokens</a></p>
