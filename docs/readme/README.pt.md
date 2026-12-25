<p align="center"><a href="https://connect-orrery.github.io/orrery/pt/"><img src="../../docs/images/hero.svg" alt="Orrery"></a></p>
<h1 align="center">Orrery</h1>
<p align="center"><b>O PC fica, o resto vai com você. E toda tela fica novinha em folha.</b><br>Onde você estiver, lá está seu Studio. Por trás de cada tela, seu melhor PC e sua IA.</p>
<h3 align="center"><a href="https://connect-orrery.github.io/orrery/pt/">Visite o site →</a></h3>
<p align="center">
  <a href="../../README.md">English</a> ·
  <a href="README.zh.md">简体中文</a> ·
  <a href="README.zh-tw.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a> ·
  <a href="README.ko.md">한국어</a> ·
  <a href="README.de.md">Deutsch</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.fr.md">Français</a> ·
  <b>Português</b>
</p>
<p align="center">
  <a href="https://github.com/connect-orrery/orrery/releases/latest"><img src="https://img.shields.io/github/v/release/connect-orrery/orrery?color=d4a54a" alt="Release"></a>
  <a href="https://github.com/connect-orrery/orrery/actions/workflows/ci.yml"><img src="https://github.com/connect-orrery/orrery/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <img src="https://img.shields.io/badge/Windows-10%20%7C%2011-5fb3d9" alt="Windows 10 and 11">
  <a href="../../LICENSE"><img src="https://img.shields.io/badge/license-Apache%202.0-66717f" alt="License"></a>
</p>

O Orrery leva a imagem do seu PC, ao vivo, para a TV, o tablet, o notebook e o celular. Seus jogos, seus arquivos, a conversa com a sua IA: abra tudo na tela que estiver na sua frente.

O Studio PC é o seu melhor computador com Windows. Como tela, serve quase tudo o que você já tem.

<p align="center"><img src="../../docs/images/screens.pt.svg" alt="O Studio PC, com sua imagem em telas em casa, no trabalho remoto, em outra casa e em um celular"></p>

## O que você pode fazer

| Exemplo | O que acontece |
| --- | --- |
| **Noite de jogos na tela grande** | Abra o Steam na TV e sua biblioteca inteira está lá. Pegue um controle, sente no sofá e jogue. |
| **Um segundo monitor, sem cabo** | Coloque um tablet ao lado do monitor e sua área de trabalho fica maior. Um notebook antigo também serve. |
| **Na viagem, só o notebook leve** | A placa de vídeo, os programas e os arquivos ficam em casa, à sua espera. Quanto mais leve o notebook, melhor. |
| **Divida com um amigo** | Ele joga da TV da casa dele. Dê só o controle, e no domingo o acesso acaba sozinho. |
| **Pergunte por que a TV está lenta** | Sua IA olha a memória, o armazenamento e os apps, e diz o que está atrapalhando. |
| **[Alivie sua Google TV](#faxina-na-sua-google-tv-com-ia)** | A IA encontra os apps de fábrica que você nunca abre. Se você concordar, ela os desativa e libera a memória que ocupavam. |

<img src="../../docs/images/home-light.pt.webp" alt="A lista de dispositivos do Orrery">

## Em casa ou fora, o mesmo PC

Até 4K a 120 quadros por segundo, com HDR.

- **Em casa, pela sua rede local (LAN).** Por Wi-Fi ou cabo, e nada sai de casa.
- **Fora, pela internet.** Criptografado pelo Tailscale, sem abrir portas no roteador. iPhones da China continental, onde a App Store não tem o Tailscale, usam o AmneziaWG.
- **A exibição que você quiser.** O dispositivo vira uma tela a mais, e as do PC continuam ligadas. Você também pode usar só esta tela ou ver o mesmo que no PC. Ao desconectar, a área de trabalho do PC volta a ser como era.
- **Permissões para cada tela.** Só ver, controle, toque ou controle total, com data para acabar, se quiser.
- **Seu celular é o controle remoto.** Veja todos os dispositivos, bloqueie o PC ou use o celular como touchpad e teclado.
- **Funciona com o que você já tem.** Android TV, Google TV, Apple TV, iOS, Android, Windows, macOS e Linux.

<p align="center">
  <img src="../../docs/images/device-light.pt.webp" width="560" alt="A página de um dispositivo, com permissões e modo de exibição">
  <img src="../../docs/images/touchpad-light.pt.webp" width="213" alt="O celular como touchpad e teclado">
</p>

<details>
<summary>As permissões em detalhe</summary>

| Permissão | Ver e abrir apps | Controle de jogo | Toque e mouse | Teclado |
| --- | :-: | :-: | :-: | :-: |
| Só ver | ✓ | – | – | – |
| Ver e usar um controle | ✓ | ✓ | – | – |
| Ver e tocar | ✓ | – | ✓ | – |
| Controle total | ✓ | ✓ | ✓ | ✓ |

Nenhuma permissão dá acesso à área de transferência, à transferência de arquivos ou a comandos do servidor.

</details>

### Qual é a velocidade?

Sua placa de vídeo codifica a imagem por hardware e a envia para a tela. Para chegar a 120 quadros por segundo, cada um pode levar no máximo 8,3 ms. Na prática, codificar um em 4K leva só cerca de:

| Placa de vídeo | Um quadro em 4K | Boa para |
| --- | --- | --- |
| Série RTX 40 | 3,4 ms | 4K a 120 quadros por segundo |
| RTX 3060 | 4–5 ms | 4K a 120 quadros por segundo |
| GTX 1060 | 7–8 ms | 4K a 60 ou 1440p a 120 |

Na mesma geração, uma placa barata faz isso quase tão rápido quanto a mais cara. A rede e a tela acrescentam um pouco de atraso cada uma. E, se a imagem engasgar, o Orrery diz de quem é a culpa: do PC, da rede ou do dispositivo. Nenhum servidor guarda ou converte a imagem no caminho.

## Sua IA vai além do PC

Sua IA mora no seu Studio PC, e você fala com ela de qualquer tela. Com complementos, ela consegue olhar dentro de outros dispositivos e fazer mudanças neles. O Android não precisa de root, e nada muda sem a sua aprovação.

Pode ser o Claude Code, o Codex, o Cursor ou qualquer outra IA compatível com MCP (Model Context Protocol).

### Complementos

TV, tablet e notebook têm hardware e sistemas diferentes. Cada complemento é escrito para um deles e, por isso, o conhece por dentro.

Os três primeiros são para Android TV e Google TV: um lê o hardware e o sistema, outro faz a limpeza dos apps e outro coloca uma tela inicial sem anúncios. Outras telas virão depois.

| Complemento | Plataforma | Finalidade |
| --- | --- | --- |
| [Relatório da TV](../../addons/android-tv/device-insight) | Android TV, Google TV | Lê hardware, software, capacidades de vídeo e configurações |
| [Limpar uma TV](../../addons/android-tv/system-debloat) | Android TV, Google TV | Desativa apps desnecessários e os restaura |
| [Tela inicial tranquila](../../addons/android-tv/home-screen) | Android TV, Google TV | Troca a tela inicial por uma sem anúncios e pode trazer a antiga de volta |

Os complementos são abertos a todos, para qualquer plataforma. [Escreva o seu](../../sdk/PROTOCOL.md) ou [conte o que falta na sua tela](https://github.com/connect-orrery/orrery/issues).

### Faxina na sua Google TV com IA

Muitas TVs saem da caixa cheias de apps que você nunca pediu: lojas, demonstrações, versões de teste. Eles abrem sozinhos e enchem a pouca memória que existe. Conecte a TV e diga ao agente de IA do seu PC:

> Me ajude a limpar minha TV com o Orrery.

Ou escolha **Passar para sua IA** no Orrery.

1. **Ela dá uma olhada.** Quanta memória e armazenamento restam, e quais apps estão instalados.
2. **Ela pergunta o que você usa.** Esses ficam. Dos outros, ela explica para que serve cada um e do que você sentiria falta.
3. **Você aprova a lista.** No máximo 10 apps por rodada, cada um pelo nome.
4. **Ela confere tudo.** A tela inicial, o teclado e o streaming precisam funcionar antes da próxima rodada.

No fim, ficam os apps que você escolheu e memória de sobra. Os outros só estão desativados, não apagados, e qualquer um pode voltar.

<p align="center">
  <img src="../../docs/images/addons-light.pt.webp" width="720" alt="O relatório de uma TV com pouca memória livre e o complemento que a limpa">
</p>
<p align="center">
  <img src="../../docs/images/approve-light.pt.webp" width="720" alt="Uma mudança pedida pela IA, aguardando aprovação">
</p>

## Como funciona

Você só abre o Orrery. Ele instala o resto, avisa quando há atualização e guia você em cada dispositivo novo.

<p align="center"><img src="../../docs/images/parts.pt.svg" alt="O Orrery no Studio PC une o mecanismo de transmissão, sua IA, a rede local, o Tailscale e o app Moonlight de cada dispositivo"></p>

- [Vibepollo](https://github.com/Nonary/Vibepollo), o mecanismo de transmissão no PC
- [Moonlight](https://moonlight-stream.org), o app em cada dispositivo
- [Tailscale](https://tailscale.com), a conexão remota

## Instalação

Requisitos: Windows 10 ou 11 em um processador Intel ou AMD de 64 bits e uma placa de vídeo com codificador de vídeo por hardware. Por enquanto, só o Windows é compatível; outros sistemas podem vir depois.

1. Baixe o `OrrerySetup.exe` da [versão mais recente](https://github.com/connect-orrery/orrery/releases/latest) e execute-o. Se o SmartScreen aparecer, escolha **Mais informações** e depois **Executar assim mesmo**.
2. Siga a configuração. Ela instala o mecanismo de transmissão e, se você quiser acesso remoto, o Tailscale.
3. Escolha **Adicionar dispositivo** e siga as etapas para o seu.

> [!TIP]
> Já usa o Sunshine, o Apollo ou o Vibepollo? Seus dispositivos continuam pareados. O Orrery funciona com o Vibepollo e o coloca no lugar dos outros dois.

### Deixe sua IA instalar

Cole isto no Claude Code, no Codex, no Cursor ou em qualquer outra IA que possa executar comandos no seu PC.

```text
Me ajude a instalar o Orrery neste PC com Windows. Leia primeiro este guia e siga-o passo a passo. Antes de cada passo, me diga o que ele faz.

https://connect-orrery.github.io/orrery/install.md
```

## Segurança

O Orrery não tem conta nem telemetria. A exposição na rede, as permissões e como verificar um download estão descritos em [SECURITY.md](../../SECURITY.md).

## Contribuir

Relatos de erros e ideias são bem-vindos nas [Issues](https://github.com/connect-orrery/orrery/issues); complementos e traduções, como pull requests. Consulte [CONTRIBUTING.md](../../CONTRIBUTING.md).

## Licença

[Apache License 2.0](../../LICENSE)

<p align="center"><a href="https://github.com/connect-orrery/orrery"><img src="../../docs/images/star.svg" width="44" alt=""></a><br>Se o Orrery ajuda você, uma estrela no GitHub ajuda outras pessoas a encontrá-lo.</p>
<p align="center"><a href="https://buymeacoffee.com/c6c6not"><img src="../../docs/images/coffee.svg" width="44" alt=""></a><br>O Orrery é gratuito e vai continuar assim. <a href="https://buymeacoffee.com/c6c6not">Me pague um café, ou mais uns tokens</a></p>
