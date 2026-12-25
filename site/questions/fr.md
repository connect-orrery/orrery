# Questions et réponses

Des réponses courtes à ce que l’on demande sur l’usage d’un seul PC sur tous les écrans.

## Sur la télé

### Comment jouer sur la télé aux jeux Steam de mon PC ?

Diffusez le PC sur la télé. Les jeux restent sur le PC et y tournent. La télé ne fait qu’afficher l’image : elle n’a besoin ni de console, ni de jeux à elle.

1. Installez Orrery sur votre PC Windows.
2. Installez l’application gratuite Moonlight depuis la boutique d’applications de la télé.
3. Dans Orrery, choisissez **Ajouter un appareil** et saisissez les 4 chiffres affichés par la télé.
4. Choisissez la résolution dans les réglages de Moonlight. Sur Android TV et Google TV, elle est de 720p au départ.
5. Choisissez Steam dans Moonlight. Steam s’ouvre en mode Big Picture, et une manette connectée à la télé le contrôle.

Steam doit être installé sur le PC.

### Quelles télés conviennent ?

Android TV, Google TV et Apple TV, avec l’application Moonlight de leur boutique. Une clé Google TV ou un boîtier Apple TV l’apporte à toute autre télé dotée d’une prise HDMI.

### Le streaming est-il assez rapide pour jouer ?

Pour la plupart des jeux, oui. Une carte graphique récente prépare une image en quelques millisecondes, et un bon réseau domestique ajoute peu de délai. Deux choses aident le plus : relier le PC au routeur par câble et activer le mode jeu de la télé. Pour les jeux de tir compétitifs, un écran relié au PC reste le meilleur choix.

### Que faire quand l’image saccade ?

Ouvrez l’appareil dans Orrery et choisissez **Chercher**. Orrery examine le dernier streaming et vous dit si c’est le PC, le réseau ou l’appareil qui était lent, et quoi changer. La cause la plus fréquente est le Wi-Fi : reliez le PC par câble, ou passez l’appareil sur le Wi-Fi 5 GHz.

Orrery aide aussi de lui-même. Si le réseau perd des données, il en envoie en plus pour réparer l’image pendant que vous regardez. Si l’image se fige parce que le réseau est trop lent, reconnectez-vous simplement : Orrery en envoie alors moins.

## D’autres écrans, d’autres lieux

### Une tablette ou un vieux portable peut-il servir de second moniteur ?

Oui. Installez-y Moonlight et ajoutez l’appareil dans Orrery. Windows le traite alors comme un moniteur de plus à côté du vôtre, sans câble. Les nouvelles fenêtres s’ouvrent dessus. Si vous préférez qu’elles s’ouvrent sur le PC, ouvrez l’appareil dans Orrery et désactivez **En faire l’écran principal**.

### Comment utiliser le PC de la maison depuis ailleurs ?

Choisissez **À la maison et ailleurs** en installant Orrery, ou activez-le plus tard dans les réglages. Vos appareils atteignent alors le PC par Tailscale, un réseau privé chiffré. Vous n’ouvrez aucun port sur votre routeur. Sur le PC, Tailscale est fourni avec Orrery. Sur chaque appareil, vous installez son application gratuite. Vous vous connectez une seule fois sur les deux.

Le PC doit être allumé et ne pas être en veille. Orrery peut l’empêcher de se mettre en veille, mais ne peut pas le réveiller.

Si Windows redémarre tout seul pour une mise à jour, le PC retrouve votre réseau privé avant même que quelqu’un ouvre une session. Orrery s’en charge quand il connecte le PC à Tailscale. Lancez le streaming, ouvrez votre session Windows, et la page d’Orrery sur votre téléphone remarche aussi.

### Est-ce que ça marche avec un iPhone de Chine continentale ?

Oui. À la maison, il fonctionne comme tout autre iPhone. L’App Store n’y propose pas Tailscale. Ailleurs, Orrery utilise donc AmneziaWG, une application gratuite qui s’y trouve. Ouvrez l’iPhone dans Orrery, préparez-le pour l’extérieur et scannez le code. Quand vous sortez, activez AmneziaWG.

Pour cela, votre routeur ouvre un port qui ne répond qu’aux téléphones ayant scanné un code. Certaines connexions internet ne laissent entrer personne de l’extérieur. Orrery le vérifie et vous le dit tout de suite. Si votre domicile reçoit une nouvelle adresse internet, Orrery vous demande de scanner un nouveau code.

Seuls ces iPhone en ont besoin. Les télés, les téléphones Android et les ordinateurs utilisent Tailscale, et les deux fonctionnent en même temps.

### Est-ce que ça marche avec un VPN ou un logiciel de proxy activé ?

Sur le PC, oui. Même si un logiciel de proxy prend en charge toutes les connexions, ce qu’on appelle souvent le mode TUN, l’image va directement à vos appareils. Si vous avez installé Tailscale vous-même, ajoutez d’abord dans le logiciel de proxy une règle qui laisse **tailscaled.exe** se connecter directement. Certains VPN ne laissent rien passer à côté d’eux. L’image passe alors par le VPN et met plus de temps.

Un téléphone ne peut avoir qu’un seul VPN actif à la fois. À la maison, il n’en faut aucun. Ailleurs, désactivez l’autre pendant que vous regardez, et activez Tailscale ou AmneziaWG.

### Un ami peut-il utiliser mon PC sur sa télé ?

Oui. Partagez le PC avec son propre compte Tailscale. Il accède ainsi à ce PC et à aucun autre de vos appareils. Orrery montre les étapes. N’autorisez à sa télé qu’une manette, et choisissez le jour où l’accès prend fin.

### Mon téléphone peut-il servir de clavier et de souris au PC ?

Oui. Autorisez-le une fois dans Orrery sur le PC. La page d’Orrery sur le téléphone a alors un pavé tactile, un clavier et la dictée, ce qui est pratique quand l’image du PC est sur la télé. Le PC indique qui le contrôle et peut y mettre fin à tout moment.

## Une télé lente, et l’IA

### Pourquoi ma Google TV est-elle lente, et que faire ?

Beaucoup de télés ont peu de mémoire, et les applications préinstallées démarrent seules et la remplissent. Le plus efficace est de désactiver celles que vous n’utilisez jamais. Un redémarrage et davantage de stockage libre aident aussi.

Orrery lit la mémoire, le stockage et les applications de la télé, et votre IA explique desquelles vous pouvez vous passer.

### Comment nettoyer une Google TV avec l’IA ?

1. Activez le débogage USB sur la télé. Orrery montre où le trouver.
2. Ouvrez la télé dans Orrery, choisissez **Connecter** et acceptez la question sur la télé.
3. Installez le module **Faire le ménage sur une télé** et choisissez **Confier à votre IA**.
4. Dites à votre IA à quoi vous sert la télé. Elle explique chacune des autres applications et demande à Orrery de désactiver celles dont vous pouvez vous passer.
5. Approuvez la demande dans Orrery. Elle donne les noms exacts, 10 au plus à la fois.

Après chaque étape, votre IA vérifie que l’écran d’accueil et le clavier fonctionnent encore. Désactivez de nouveau le débogage USB quand vous avez fini.

### Puis-je me débarrasser des publicités sur l’écran d’accueil de la télé ?

Sur beaucoup de télés, oui. Installez le module **Un écran d’accueil apaisé** et choisissez **Confier à votre IA**. Votre IA propose des écrans d’accueil du Play Store de la télé. Vous installez celui qui vous plaît, et Orrery le met en place.

Les recommandations disparaissent aussi, ainsi que le panneau des réglages rapides sur une Google TV. S’ils vous manquent, une seule étape remet l’ancien écran d’accueil. Certains fabricants n’acceptent pas d’autre écran d’accueil. Tout reste alors comme avant.

### Cela peut-il abîmer ma télé ?

Chaque étape peut être annulée. Les applications sont désactivées, pas supprimées, et Orrery peut réactiver chacune d’elles. La télé n’est pas rootée. Orrery refuse de désactiver ce dont la télé a besoin, comme l’écran d’accueil et le clavier, et rien ne change avant votre accord.

### Quelle IA puis-je utiliser ?

Tout agent IA qui tourne sur votre PC et peut y exécuter des commandes, ou qui est compatible avec le Model Context Protocol (MCP). Par exemple :

- **Claude Code**, d’Anthropic.
- **Codex**, d’OpenAI, l’entreprise de ChatGPT. Vous pouvez vous connecter avec votre compte ChatGPT.
- **Cursor**, un éditeur de code avec un agent IA intégré.
- **DeepSeek** et d’autres modèles, au moyen d’un agent qui sait s’en servir. La documentation de DeepSeek explique comment l’utiliser dans Claude Code.

Un chat dans le navigateur ne suffit pas, car il n’a pas accès aux programmes de votre PC.

L’agent tourne avec votre propre compte. Orrery lui-même ne contient aucune IA et n’envoie rien à aucune.

## Bien choisir

### En quoi Orrery diffère-t-il de Moonlight et de Sunshine ?

Il s’appuie sur eux. Moonlight est l’application sur chaque écran. Vibepollo, un parent de Sunshine, est le moteur sur le PC. Orrery les met en place et ajoute ce qui manque à toute une maison : des droits et des dates de fin pour chaque appareil, une page pour votre téléphone, la connexion depuis ailleurs, un diagnostic des streamings lents et des modules pour votre IA.

Si vous aimez configurer Sunshine à la main et n’avez qu’un écran, vous n’avez pas besoin d’Orrery.

### Orrery, Steam Link, Parsec ou Chrome Remote Desktop ?

Cela dépend de l’écran et de ce que vous y faites.

| | Orrery | Steam Link | Parsec | Chrome Remote Desktop |
| --- | --- | --- | --- | --- |
| Application pour télé | Android TV, Google TV, Apple TV | Android TV, Apple TV | aucune | aucune |
| Application pour iPhone et iPad | oui | oui | aucune | oui |
| Fonctionne dans un navigateur | non | non | oui | oui |
| Prix | gratuit, open source | gratuit | gratuit pour un usage personnel, plus avec un abonnement | gratuit |
| Idéal pour | plusieurs écrans à la maison, et une IA qui fait le ménage sur la télé | les jeux Steam uniquement | travailler depuis un autre ordinateur | dépanner vite l’ordinateur de quelqu’un |

D’après les pages des éditeurs, décembre 2026.

### Quand vaut-il mieux choisir autre chose ?

- Votre ordinateur principal est sous macOS ou Linux. Pour l’instant, Orrery ne prend en charge que Windows ; d’autres systèmes suivront peut-être.
- Vous voulez vous connecter depuis un navigateur, sans installer d’application.
- Vous devez échanger des fichiers ou le presse-papiers entre les ordinateurs. Orrery s’en passe volontairement.

## Vie privée, prix et PC

### Mon image passe-t-elle par le serveur de quelqu’un d’autre ?

Chez vous, non. Elle va du PC à l’écran par votre propre réseau. Depuis ailleurs, Tailscale relie les deux directement dès qu’il le peut. Certains réseaux ne le permettent pas : l’image passe alors par un serveur de Tailscale, chiffrée, de sorte que personne ne peut l’y voir. Orrery indique lequel des deux cas s’applique. Il n’a ni serveurs, ni compte, ni télémétrie.

### Combien cela coûte-t-il ?

Rien. Orrery est open source, sous licence Apache 2.0. Moonlight et Vibepollo sont gratuits aussi, et Tailscale a une offre gratuite pour un usage personnel.

### De quel PC ai-je besoin ?

Windows 10 ou 11 sur un processeur Intel ou AMD 64 bits, et une carte graphique dotée d’un encodeur vidéo, ce qu’ont presque toutes les cartes des dix dernières années. L’édition Famille de Windows convient. Une RTX 3060 suffit pour la 4K à 120 images par seconde, et une GTX 1060 pour la 4K à 60. Un PC à processeur ARM, comme un Snapdragon, ne peut pas encore diffuser.

### J’utilise déjà Sunshine, Apollo ou Vibepollo. Que devient-il ?

Orrery fonctionne avec Vibepollo, qui est basé sur les deux autres. Si vous avez Vibepollo, Orrery le conserve, avec tous les appareils associés. Une seule chose change : Orrery remplace l’identifiant de sa page de réglages, car tout se règle désormais dans Orrery.

Si vous avez Sunshine ou Apollo, OrrerySetup vous demande votre accord, puis met Vibepollo à sa place. Vos réglages sont conservés et vos appareils se connectent comme avant, sans nouvelle association.

### Comment passer à un nouveau PC ?

Installez Orrery sur le nouveau PC et ajoutez-y vos appareils. Comptez environ 3 minutes par appareil, il n’y a rien à copier. La page d’Orrery sur votre téléphone change aussi d’adresse : vous la trouverez sur le nouveau PC, sous **Réglages**, **Sur votre téléphone**.

Si un module a désactivé des applications sur votre télé, réactivez-les d’abord depuis l’ancien PC, car le nouveau n’en sait rien. Désinstallez ensuite Orrery de l’ancien PC.

### Comment le désinstaller ?

Dans Windows, ouvrez **Paramètres > Applications** et supprimez Orrery. Ses modifications du moteur de streaming sont alors annulées. Orrery vous demande s’il faut aussi supprimer le moteur lui-même, Vibepollo. Si vous le gardez, les appareils ajoutés peuvent encore se connecter. Le Tailscale fourni avec Orrery est supprimé aussi. Si vous avez installé Tailscale vous-même, il reste.

Si un module a désactivé des applications sur votre télé, réactivez-les d’abord dans Orrery.

Si vous continuez à utiliser Vibepollo sans Orrery, sa page de réglages a besoin d’un nouvel identifiant. Ouvrez PowerShell en tant qu’administrateur, exécutez **& "C:\Program Files\Apollo\sunshine.exe" --creds NAME PASSWORD** avec le nom et le mot de passe de votre choix, puis redémarrez le PC.

### Une fenêtre bleue de Windows bloque OrrerySetup. Est-ce sûr ?

Windows affiche cette fenêtre pour les programmes que peu de gens ont téléchargés jusqu’ici. Orrery en fait partie, et il n’est pas signé avec un certificat payant. Choisissez **Informations complémentaires**, puis **Exécuter quand même**. Si votre navigateur retient déjà le téléchargement, dites-lui de conserver le fichier.

Ne le faites qu’avec un fichier venant de ce site ou de la page d’Orrery sur GitHub. GitHub le compile à partir du code source public, et [vous pouvez vérifier que votre copie est authentique](https://github.com/connect-orrery/orrery/blob/main/SECURITY.md#verify-a-download).
