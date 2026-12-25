# Perguntas e respostas

Respostas curtas para o que as pessoas perguntam sobre usar um só PC em todas as telas.

## Na TV

### Como jogo na TV os jogos Steam do meu PC?

Transmita o PC para a TV. Os jogos ficam no PC e rodam lá. A TV só mostra a imagem, então não precisa de videogame nem de jogos próprios.

1. Instale o Orrery no seu PC com Windows.
2. Instale o app gratuito Moonlight pela loja de apps da TV.
3. No Orrery, escolha **Adicionar dispositivo** e digite os 4 números que a TV mostra.
4. Escolha a resolução nas configurações do Moonlight. No Android TV e no Google TV, ela começa em 720p.
5. Escolha Steam no Moonlight. O Steam abre no modo Big Picture, e um controle conectado à TV o comanda.

O Steam precisa estar instalado no PC.

### Quais TVs funcionam?

Android TV, Google TV e Apple TV, com o app Moonlight da loja delas. Um dispositivo Google TV ou um Apple TV leva o app a qualquer outra TV com HDMI.

### A transmissão é rápida o bastante para jogos?

Para a maioria dos jogos, sim. Uma placa de vídeo recente prepara um quadro em poucos milissegundos, e uma boa rede doméstica acrescenta pouco. Duas coisas ajudam mais: ligar o PC ao roteador por cabo e ativar o modo de jogo da TV. Para jogos de tiro competitivos, uma tela junto ao PC continua sendo a melhor escolha.

### O que faço quando a imagem trava?

Abra o dispositivo no Orrery e escolha **Descobrir**. O Orrery analisa a última transmissão e diz se o lento foi o PC, a rede ou o dispositivo, e o que mudar. A causa mais comum é o Wi-Fi: ligue o PC por cabo ou passe o dispositivo para o Wi-Fi de 5 GHz.

O Orrery também ajuda sozinho. Se a rede perde dados, ele envia dados extras para reparar a imagem enquanto você assiste. Se a imagem para porque a rede é lenta demais, é só conectar de novo: o Orrery passa a enviar menos.

## Outras telas, outros lugares

### Um tablet ou um notebook antigo pode ser um segundo monitor?

Sim. Instale o Moonlight nele e adicione-o no Orrery. O Windows passa a tratá-lo como mais um monitor ao lado do seu, sem cabo. As novas janelas se abrem nele. Se preferir que elas se abram no PC, abra o dispositivo no Orrery e desative **Usar como tela principal**.

### Como uso o PC de casa quando estou em outro lugar?

Escolha **Em casa e fora** ao instalar o Orrery, ou ative isso depois nas configurações. Seus dispositivos chegam ao PC pelo Tailscale, uma rede privada criptografada. Você não abre nenhuma porta no roteador. No PC, o Tailscale vem com o Orrery. Em cada dispositivo, você instala o app gratuito dele. O login é feito uma vez em cada um.

O PC precisa estar ligado e não pode estar em suspensão. O Orrery pode mantê-lo ativo, mas não consegue tirá-lo da suspensão.

Se o Windows reiniciar sozinho para se atualizar, o PC volta à sua rede privada antes de alguém entrar. O Orrery cuida disso ao conectar o PC ao Tailscale. Inicie a transmissão e entre no Windows, e a página do Orrery no celular também volta a funcionar.

### Funciona com um iPhone da China continental?

Sim. Em casa, ele funciona como qualquer outro iPhone. A App Store de lá não tem o Tailscale, então fora de casa o Orrery usa o AmneziaWG, um app gratuito que existe lá. Abra o iPhone no Orrery, prepare-o para usar fora de casa e escaneie o código. Ao sair de casa, ative o AmneziaWG.

Para isso, seu roteador abre uma porta que só responde a celulares que escanearam um código. Algumas conexões de internet não deixam ninguém entrar de fora. O Orrery verifica isso e avisa na hora. Se a sua casa receber um novo endereço de internet, o Orrery pede que você escaneie um novo código.

Só esses iPhones precisam disso. TVs, celulares Android e computadores usam o Tailscale, e os dois funcionam ao mesmo tempo.

### Funciona com uma VPN ou um programa de proxy ligado?

No PC, sim. Mesmo que um programa de proxy assuma todas as conexões, o que costuma se chamar modo TUN, a imagem vai direto para os seus dispositivos. Se você mesmo instalou o Tailscale, adicione antes uma regra no programa de proxy que deixe o **tailscaled.exe** se conectar diretamente. Algumas VPNs não deixam nada passar por fora delas. Nesse caso, a imagem passa pela VPN e demora mais.

Um celular só pode ter uma VPN ativa por vez. Em casa, você não precisa de nenhuma. Fora de casa, desligue a outra enquanto assiste e ative o Tailscale ou o AmneziaWG.

### Um amigo pode usar meu PC na TV dele?

Sim. Compartilhe o PC com a conta do Tailscale dele. Assim ele alcança este PC e nenhum dos seus outros dispositivos. O Orrery mostra os passos. Permita à TV dele só um controle e escolha o dia em que o acesso termina.

### Meu celular pode ser o teclado e o mouse do PC?

Sim. Permita isso uma vez no Orrery no PC. A página do Orrery no celular passa a ter touchpad, teclado e ditado, o que é prático quando a imagem do PC está na TV. O PC mostra quem está no controle e pode encerrar a qualquer momento.

## Uma TV lenta, e a IA

### Por que minha Google TV está lenta, e o que ajuda?

Muitas TVs têm pouca memória, e os apps de fábrica iniciam sozinhos e a enchem. O que mais ajuda é desativar os que você nunca usa. Reiniciar e liberar armazenamento também ajudam.

O Orrery lê a memória, o armazenamento e os apps da TV, e sua IA explica quais você pode dispensar.

### Como limpo uma Google TV com IA?

1. Ative a depuração USB na TV. O Orrery mostra onde fica.
2. Abra a TV no Orrery, escolha **Conectar** e aceite a pergunta na TV.
3. Instale o complemento **Limpar uma TV** e escolha **Passar para sua IA**.
4. Diga à sua IA para que você usa a TV. Ela explica cada um dos outros apps e pede ao Orrery para desativar os que você pode dispensar.
5. Aprove o pedido no Orrery. Ele lista os nomes exatos, no máximo 10 por vez.

Depois de cada rodada, a IA confere se a tela inicial e o teclado ainda funcionam. Desative a depuração USB de novo quando terminar.

### Dá para tirar os anúncios da tela inicial da TV?

Em muitas TVs, sim. Instale o complemento **Tela inicial tranquila** e escolha **Passar para sua IA**. Sua IA sugere telas iniciais da Play Store da própria TV. Você instala a que preferir, e o Orrery passa a usá-la.

As recomendações também somem e, em uma Google TV, o painel de configurações rápidas. Se sentir falta, um único passo traz a tela antiga de volta. Alguns fabricantes não permitem outra tela inicial. Nesse caso, tudo fica como estava.

### Isso pode estragar minha TV?

Cada passo pode ser desfeito. Os apps são desativados, não apagados, e o Orrery pode reativar cada um. Não é feito root na TV. O Orrery se recusa a desativar o que a TV precisa para funcionar, como a tela inicial e o teclado, e nada muda antes da sua aprovação.

### Qual IA posso usar?

Qualquer agente de IA que rode no seu PC e possa executar comandos nele, ou que seja compatível com o Model Context Protocol (MCP). Por exemplo:

- **Claude Code**, da Anthropic.
- **Codex**, da OpenAI, a empresa do ChatGPT. Você pode entrar com a sua conta do ChatGPT.
- **Cursor**, um editor de código com um agente de IA embutido.
- **DeepSeek** e outros modelos, por meio de um agente que funcione com eles. A documentação do DeepSeek explica como usá-lo no Claude Code.

Um chat no navegador não basta, porque ele não alcança os programas do seu PC.

O agente roda com a sua própria conta. O Orrery em si não contém nenhuma IA e não envia nada a nenhuma.

## Como escolher

### Qual é a diferença entre o Orrery, o Moonlight e o Sunshine?

O Orrery se apoia neles. O Moonlight é o app em cada tela. O Vibepollo, parente do Sunshine, é o mecanismo no PC. O Orrery configura os dois e acrescenta o que falta para uma casa inteira: permissões e datas de término para cada dispositivo, uma página para o celular, a conexão de outros lugares, um diagnóstico para transmissões lentas e complementos para sua IA.

Se você gosta de configurar o Sunshine à mão e tem uma só tela, não precisa do Orrery.

### Orrery, Steam Link, Parsec ou Chrome Remote Desktop?

Depende da tela e do que você faz nela.

| | Orrery | Steam Link | Parsec | Chrome Remote Desktop |
| --- | --- | --- | --- | --- |
| App para TV | Android TV, Google TV, Apple TV | Android TV, Apple TV | nenhum | nenhum |
| App para iPhone e iPad | sim | sim | nenhum | sim |
| Funciona no navegador | não | não | sim | sim |
| Preço | grátis, código aberto | grátis | grátis para uso pessoal, mais com assinatura | grátis |
| Melhor para | várias telas em casa, e uma IA que faz a faxina na TV | só jogos do Steam | trabalhar de outro computador | ajudar rápido no computador de alguém |

Segundo as páginas dos fabricantes, dezembro de 2026.

### Quando devo escolher outra coisa?

- Seu computador principal usa macOS ou Linux. Por enquanto, o Orrery só funciona no Windows; outros sistemas podem vir depois.
- Você quer se conectar pelo navegador, sem instalar um app.
- Você precisa trocar arquivos ou a área de transferência entre os computadores. O Orrery deixa isso de fora de propósito.

## Privacidade, preço e o PC

### Minha imagem passa pelo servidor de outra pessoa?

Em casa, não. Ela vai do PC para a tela pela sua própria rede. De outros lugares, o Tailscale conecta os dois diretamente sempre que pode. Algumas redes não permitem isso, e a imagem passa então por um servidor do Tailscale, criptografada, de modo que ninguém lá consegue vê-la. O Orrery mostra qual dos dois casos é. Ele não tem servidores, conta nem telemetria.

### Quanto custa?

Nada. O Orrery é de código aberto, sob a licença Apache 2.0. O Moonlight e o Vibepollo também são gratuitos, e o Tailscale tem um plano gratuito para uso pessoal.

### De qual PC eu preciso?

Windows 10 ou 11 em um processador Intel ou AMD de 64 bits e uma placa de vídeo com codificador de vídeo, que quase todas as dos últimos dez anos têm. A edição Home do Windows serve. Uma RTX 3060 basta para 4K a 120 quadros por segundo, e uma GTX 1060 para 4K a 60. Um PC com processador ARM, como um Snapdragon, ainda não consegue transmitir.

### Já uso Sunshine, Apollo ou Vibepollo. O que acontece com ele?

O Orrery funciona com o Vibepollo, que é baseado nos outros dois. Se você tem o Vibepollo, o Orrery o mantém, com todos os dispositivos pareados. Só uma coisa muda: o Orrery troca o login da página de configurações, porque agora tudo é configurado no Orrery.

Se você tem o Sunshine ou o Apollo, o OrrerySetup pergunta antes e depois coloca o Vibepollo no lugar dele. Suas configurações são mantidas, e seus dispositivos se conectam como antes, sem parear de novo.

### Como passo para um PC novo?

Instale o Orrery no PC novo e adicione seus dispositivos lá. Leva cerca de 3 minutos por dispositivo e não é preciso copiar nada. A página do Orrery no seu celular também muda de endereço: você a encontra no PC novo, em **Configurações**, **No seu celular**.

Se um complemento desativou apps na sua TV, reative-os antes pelo PC antigo, porque o novo não sabe deles. Depois, desinstale o Orrery do PC antigo.

### Como faço para desinstalar?

No Windows, abra **Configurações > Aplicativos** e remova o Orrery. Isso também desfaz as mudanças dele no mecanismo de transmissão. O Orrery pergunta se o mecanismo em si, o Vibepollo, também deve sair. Se você o mantiver, os dispositivos adicionados ainda podem se conectar. O Tailscale que veio com o Orrery também é removido. Se você mesmo instalou o Tailscale, ele fica.

Se um complemento desativou apps na sua TV, reative-os antes no Orrery.

Se você continuar usando o Vibepollo sem o Orrery, a página de configurações dele precisa de um novo login. Abra o PowerShell como administrador, execute **& "C:\Program Files\Apollo\sunshine.exe" --creds NAME PASSWORD** com o nome e a senha que quiser e reinicie o PC.

### Uma janela azul do Windows bloqueia o OrrerySetup. É seguro?

O Windows mostra essa janela para programas que pouca gente baixou até agora. O Orrery é um deles e não é assinado com um certificado pago. Escolha **Mais informações** e depois **Executar assim mesmo**. Se antes disso o navegador segurar o download, diga a ele para manter o arquivo.

Faça isso só com um arquivo deste site ou da página do Orrery no GitHub. O GitHub o compila a partir do código-fonte público, e [você pode conferir se a sua cópia é autêntica](https://github.com/connect-orrery/orrery/blob/main/SECURITY.md#verify-a-download).
