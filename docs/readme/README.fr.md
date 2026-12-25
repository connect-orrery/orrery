<p align="center"><a href="https://connect-orrery.github.io/orrery/fr/"><img src="../../docs/images/hero.svg" alt="Orrery"></a></p>
<h1 align="center">Orrery</h1>
<p align="center"><b>Le PC reste, le bureau voyage. Chaque écran retrouve l’éclat du neuf.</b><br>Où que vous soyez, votre Studio vous suit. Derrière chaque écran, votre meilleur PC et votre IA.</p>
<h3 align="center"><a href="https://connect-orrery.github.io/orrery/fr/">Voir le site →</a></h3>
<p align="center">
  <a href="../../README.md">English</a> ·
  <a href="README.zh.md">简体中文</a> ·
  <a href="README.zh-tw.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a> ·
  <a href="README.ko.md">한국어</a> ·
  <a href="README.de.md">Deutsch</a> ·
  <a href="README.es.md">Español</a> ·
  <b>Français</b> ·
  <a href="README.pt.md">Português</a>
</p>
<p align="center">
  <a href="https://github.com/connect-orrery/orrery/releases/latest"><img src="https://img.shields.io/github/v/release/connect-orrery/orrery?color=d4a54a" alt="Release"></a>
  <a href="https://github.com/connect-orrery/orrery/actions/workflows/ci.yml"><img src="https://github.com/connect-orrery/orrery/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <img src="https://img.shields.io/badge/Windows-10%20%7C%2011-5fb3d9" alt="Windows 10 and 11">
  <a href="../../LICENSE"><img src="https://img.shields.io/badge/license-Apache%202.0-66717f" alt="License"></a>
</p>

Orrery envoie l’image de votre PC, en direct, sur la télé, la tablette, le portable et le téléphone. Vos jeux, vos fichiers, la conversation avec votre IA : ouvrez-les sur l’écran que vous avez devant vous.

Le Studio PC, c’est votre meilleur ordinateur sous Windows. Côté écrans, presque tout ce que vous avez déjà fait l’affaire.

<p align="center"><img src="../../docs/images/screens.fr.svg" alt="Le Studio PC, avec son image sur des écrans à la maison, en télétravail, dans une autre maison et sur un téléphone"></p>

## Ce que vous pouvez en faire

| Exemple | Ce qui se passe |
| --- | --- |
| **Soirée jeux sur grand écran** | Ouvrez Steam sur la télé, et toute votre bibliothèque est là. Une manette, le canapé, et c’est parti. |
| **Un second écran, sans câble** | Posez une tablette à côté de votre écran, et votre bureau s’élargit. Un vieux portable fait aussi bien l’affaire. |
| **En voyage, le portable léger suffit** | La carte graphique, les logiciels et les fichiers vous attendent à la maison. Plus le portable est léger, mieux c’est. |
| **Partagez-le avec un ami** | Il joue depuis sa propre télé. Donnez-lui la manette et rien d’autre : dimanche, l’accès s’arrête tout seul. |
| **Demandez pourquoi la télé rame** | Votre IA passe en revue la mémoire, le stockage et les applications, puis vous dit ce qui la ralentit. |
| **[Allégez votre Google TV](#grand-ménage-de-votre-google-tv-avec-lia)** | L’IA repère les applications préinstallées que vous n’ouvrez jamais. Si vous êtes d’accord, elle les désactive et libère la mémoire qu’elles occupaient. |

<img src="../../docs/images/home-light.fr.webp" alt="La liste des appareils d’Orrery">

## Chez vous ou ailleurs, le même PC

Jusqu’à 4K à 120 images par seconde, avec HDR.

- **Chez vous, par votre réseau local (LAN).** En Wi-Fi ou par câble, et rien ne sort de la maison.
- **Ailleurs, par internet.** Chiffré par Tailscale, sans ouvrir de port sur votre routeur. Les iPhone de Chine continentale, où l’App Store ne propose pas Tailscale, utilisent AmneziaWG.
- **L’affichage que vous voulez.** L’appareil est un écran de plus, et ceux du PC restent allumés. Vous pouvez aussi n’utiliser que cet écran, ou voir la même chose que sur le PC. À la déconnexion, le bureau du PC est comme avant.
- **Des droits pour chaque écran.** Voir seulement, manette, tactile ou contrôle total, avec une date de fin si vous voulez.
- **Votre téléphone sert de télécommande.** Voyez chaque appareil, verrouillez le PC ou utilisez le téléphone comme pavé tactile et clavier.
- **Compatible avec ce que vous avez.** Android TV, Google TV, Apple TV, iOS, Android, Windows, macOS et Linux.

<p align="center">
  <img src="../../docs/images/device-light.fr.webp" width="560" alt="La page d’un appareil, avec ses autorisations et son mode d’affichage">
  <img src="../../docs/images/touchpad-light.fr.webp" width="213" alt="Le téléphone comme pavé tactile et clavier">
</p>

<details>
<summary>Les autorisations en détail</summary>

| Autorisation | Voir et ouvrir des applications | Manette | Tactile et souris | Clavier |
| --- | :-: | :-: | :-: | :-: |
| Voir seulement | ✓ | – | – | – |
| Voir et jouer à la manette | ✓ | ✓ | – | – |
| Voir et toucher | ✓ | – | ✓ | – |
| Contrôle total | ✓ | ✓ | ✓ | ✓ |

Aucune autorisation ne donne accès au presse-papiers, au transfert de fichiers ni aux commandes du serveur.

</details>

### Est-ce rapide ?

Votre carte graphique se charge de l’encodage matériel, puis envoie l’image à l’écran. Pour tenir 120 images par seconde, chacune doit être prête en 8,3 ms au maximum. En réalité, en encoder une en 4K ne prend qu’environ :

| Carte graphique | Une image 4K | Idéal pour |
| --- | --- | --- |
| Série RTX 40 | 3,4 ms | 4K à 120 images par seconde |
| RTX 3060 | 4–5 ms | 4K à 120 images par seconde |
| GTX 1060 | 7–8 ms | 4K à 60 ou 1440p à 120 |

Au sein d’une même génération, une carte bon marché est presque aussi rapide que la meilleure. Le réseau et l’écran ajoutent chacun un peu de délai. Et si l’image saccade, Orrery vous dit d’où cela vient : du PC, du réseau ou de l’appareil. Aucun serveur ne stocke ni ne convertit l’image en chemin.

## Votre IA va plus loin que le PC

Votre IA vit sur votre Studio PC, et vous pouvez lui parler depuis n’importe quel écran. Avec les modules, elle peut regarder à l’intérieur d’autres appareils et y faire des changements. Android n’a pas besoin de root, et rien ne change sans votre accord.

Ce peut être Claude Code, Codex, Cursor ou toute autre IA compatible avec MCP (Model Context Protocol).

### Modules

Télé, tablette, ordinateur portable : le matériel et le système changent. Chaque module est écrit pour l’un d’eux, et le connaît donc de l’intérieur.

Les trois premiers sont pour Android TV et Google TV : l’un lit le matériel et le système, un autre fait le tri dans les applications, et le dernier installe un écran d’accueil sans publicité. D’autres écrans suivront.

| Module | Plateforme | Rôle |
| --- | --- | --- |
| [Rapport sur la télé](../../addons/android-tv/device-insight) | Android TV, Google TV | Lit le matériel, le logiciel, les capacités vidéo et les réglages |
| [Faire le ménage sur une télé](../../addons/android-tv/system-debloat) | Android TV, Google TV | Désactive les applications inutiles et les rétablit |
| [Un écran d’accueil apaisé](../../addons/android-tv/home-screen) | Android TV, Google TV | Remplace l’écran d’accueil par un autre sans publicité et peut remettre l’ancien |

Les modules sont ouverts à tous, pour toutes les plateformes. [Écrivez le vôtre](../../sdk/PROTOCOL.md), ou [dites-nous ce qui manque à votre écran](https://github.com/connect-orrery/orrery/issues).

### Grand ménage de votre Google TV avec l’IA

Beaucoup de télés sortent du carton pleines d’applications que vous n’avez jamais demandées : boutiques, démos, versions d’essai. Elles se lancent toutes seules et remplissent le peu de mémoire disponible. Connectez la télé, et dites à l’agent IA de votre PC :

> Aide-moi à nettoyer ma télé avec Orrery.

Ou choisissez **Confier à votre IA** dans Orrery.

1. **Elle fait le point.** Combien de mémoire et de stockage il reste, et quelles applications sont installées.
2. **Elle demande ce que vous utilisez.** Celles-là restent. Pour les autres, elle explique à quoi elles servent et ce qui vous manquerait.
3. **Vous approuvez la liste.** 10 applications au plus par tour, chacune citée par son nom.
4. **Elle vérifie une dernière fois.** L’écran d’accueil, le clavier et le streaming doivent fonctionner avant le tour suivant.

À la fin, il reste les applications que vous avez choisies et de la mémoire à revendre. Les autres sont seulement désactivées, pas supprimées : chacune peut revenir.

<p align="center">
  <img src="../../docs/images/addons-light.fr.webp" width="720" alt="Le rapport d’une télé avec peu de mémoire libre, et le module qui la nettoie">
</p>
<p align="center">
  <img src="../../docs/images/approve-light.fr.webp" width="720" alt="Un changement demandé par l’IA, en attente d’approbation">
</p>

## Comment ça marche

Vous n’ouvrez qu’Orrery. Il installe le reste, vous prévient des mises à jour et vous guide pour chaque appareil ajouté.

<p align="center"><img src="../../docs/images/parts.fr.svg" alt="Orrery sur le Studio PC relie le moteur de streaming, votre IA, le réseau local, Tailscale et l’application Moonlight de chaque appareil"></p>

- [Vibepollo](https://github.com/Nonary/Vibepollo), le moteur de streaming sur le PC
- [Moonlight](https://moonlight-stream.org), l’application sur chaque appareil
- [Tailscale](https://tailscale.com), la connexion à distance

## Installation

Configuration requise : Windows 10 ou 11 sur un processeur Intel ou AMD 64 bits, et une carte graphique avec encodeur vidéo matériel. Seul Windows est pris en charge pour l’instant ; d’autres systèmes suivront peut-être.

1. Téléchargez `OrrerySetup.exe` depuis la [dernière version](https://github.com/connect-orrery/orrery/releases/latest) et lancez-le. Si SmartScreen s’affiche, choisissez **Informations complémentaires**, puis **Exécuter quand même**.
2. Suivez l’installation. Elle met en place le moteur de streaming et, si vous voulez un accès à distance, Tailscale.
3. Choisissez **Ajouter un appareil** et suivez les étapes pour le vôtre.

> [!TIP]
> Vous utilisez déjà Sunshine, Apollo ou Vibepollo ? Vos appareils restent associés. Orrery fonctionne avec Vibepollo et le met à la place des deux autres.

### Confier l’installation à votre IA

Collez ceci dans Claude Code, Codex, Cursor ou toute autre IA capable d’exécuter des commandes sur votre PC.

```text
Aide-moi à installer Orrery sur ce PC Windows. Lis d’abord ce guide, puis suis-le étape par étape. Avant chaque étape, dis-moi ce qu’elle fait.

https://connect-orrery.github.io/orrery/install.md
```

## Sécurité

Orrery n’a ni compte ni télémétrie. L’exposition réseau, les autorisations et la vérification d’un téléchargement sont décrites dans [SECURITY.md](../../SECURITY.md).

## Contribuer

Les rapports de bugs et les idées sont les bienvenus dans les [Issues](https://github.com/connect-orrery/orrery/issues), les modules et les traductions en pull request. Voir [CONTRIBUTING.md](../../CONTRIBUTING.md).

## Licence

[Apache License 2.0](../../LICENSE)

<p align="center"><a href="https://github.com/connect-orrery/orrery"><img src="../../docs/images/star.svg" width="44" alt=""></a><br>Si Orrery vous aide, une étoile sur GitHub aide d’autres à le trouver.</p>
<p align="center"><a href="https://buymeacoffee.com/c6c6not"><img src="../../docs/images/coffee.svg" width="44" alt=""></a><br>Orrery est gratuit et le restera. <a href="https://buymeacoffee.com/c6c6not">Offrez-moi un café, ou quelques tokens</a></p>
