# Gocéan : Simulation d'un Écosystème Marin

Gocéan est un projet de simulation interactif d'un écosystème marin, où des agents autonomes (sardines, barracudas et pêcheurs) interagissent selon des comportements biologiques. Cette simulation, en temps réel, repose sur une logique de systèmes multi-agents et utilise la bibliothèque graphique **Ebiten** pour l'affichage.

---

## 🚀 Fonctionnalités

### Simulation Multi-Agents
- **Sardines** : 
  - Se déplacent en groupes selon des règles de cohésion, d'alignement et de séparation (modèle de Boids).
  - Vision limitée à une zone circulaire définie.
  - Capacité de reproduction sous conditions spécifiques (limite de surpopulation, proximité d’un partenaire).
  - Possèdent des caractéristiques individuelles :
    - **Énergie** : Permet de se déplacer 30% plus vite en cas de fuite mais diminue, se régénère en mouvement de Boid.
    - **Vision** : Définie par un rayon.
    - **Vitesse** : Vitesse de base sans déplacement amélioré par l'énergie.

- **Barracudas** :
  - Prédateurs des sardines.
  - Poursuivent les sardines détectées dans leur champ de vision avec du steering.
  - Comportement semi-aléatoire lorsqu’aucune proie n’est détectée, ils suivent une direction pendant un temps donnée.
  - Lorsque l'un d'entre eux mange une sardine, alors il effectue un cycle de mouvement selon une direction aléatoire.

- **Pêcheurs** :
  - Agents fixes ou mobiles avec une capacité limitée de capture.
  - Stratégie de déplacement pour maximiser les captures.
  - Gestion de leur zone d’influence.

### Comportements Biologiques
Boid: 
- Cohésion : Tendance à rester groupés pour les sardines.
- Séparation : Évitement des collisions entre agents proches.
- Alignement : Synchronisation des vitesses et orientations dans un banc.

- Gestion énergétique : Les agents consomment et régénèrent leur énergie via des actions spécifiques.

### Interface Visuelle
- Affichage graphique en temps réel des agents et de leur environnement.
- Sprites personnalisés pour chaque type d’agent :
  - Sardines : 🐟
  - Barracudas : 🦈
  - Pêcheurs : 🎣
- Animation fluide des déplacements et interactions.
- Possibilité de représenter les zones de perception des agents et les chemins parcourus.

### Paramètres Configurables
- Dimensions de la grille (colonnes, lignes).
- Nombre initial d’agents par type (sardines, barracudas, pêcheurs).
- Durée maximale de la simulation.

---

## 🛠️ Structure du Projet

### 1. Backend (`back/`)
Implémente la logique principale de la simulation :
- **`agents.go`** : Contient la logique de base des agents (sardines, barracudas, pêcheurs).
- **`env.go`** : Gère l’environnement global et les interactions entre agents.
- **`pecheur.go`** :
  - Modélisation de pêcheurs, gestion de leurs actions et captures.
- **`sardinesworld.go`** :
  - Logique spécifique aux sardines (déplacements, reproduction, interactions).
- **`simu.go`** :
  - Contrôle principal de la simulation (démarrage, étapes, durée).

### 2. Frontend (`front/`)
Affiche l’état visuel de la simulation :
- **`env.go`** :
  - Représentation graphique des agents et de leur environnement.
  - Affichage des sprites des agents (sardines, barracudas, pêcheurs).
  - Gestion des dimensions de la fenêtre.

### 3. Point d’Entrée (`main.go`)
- Configure les dimensions de la grille.
- Initialise les agents (sardines, barracudas, pêcheurs).
- Démarre la simulation avec **Ebiten**.

---

## 📋 Prérequis

1. **Go** : version 1.23.1.
2. **Ebiten** : bibliothèque de rendu graphique en 2D.
3. **Fichiers d'images** dans le répertoire `front/images/*` :
   - `background.png` : Image d’arrière-plan.
   - `sardine_species1.png` : Sprite des sardines.
   - `barracuda_species2.png` : Sprite des barracudas.
   - `fishing_road.png.png` : Sprite des pêcheurs.

---

## 🚀 Installation

1. Clonez le dépôt :
   ```bash
   git clone https://gitlab.utc.fr/jtchuend/projetsimulationia04.git

   ```

2. Installez les dépendances avec **Go Modules** :
   ```bash
   go mod tidy
   ```

3. Vérifiez que les fichiers image requis sont présents dans le répertoire `assets/`.

---

## ▶️ Utilisation

1. Compilez et lancez la simulation :
   ```bash
   go run ./main/main.go
   ```

2. La simulation s’ouvrira dans une fenêtre graphique. Observez l’écosystème marin en action !

---

## 🔧 Personnalisation

Modifiez les paramètres de la simulation dans **`main.go`** :
- **Dimensions de la grille** :
  ```go
  rows, cols := 200., 200.
  ```
- **Nombre initial d’agents** :
  ```go
  simu := back.NewSimulation([]int{20, 3, 1}, rows, cols, maxDuration)
  // Sardines : 20, Barracudas : 3, Pêcheurs : 1
  ```
- **Durée maximale de la simulation** :
  ```go
  maxDuration := 1600 * time.Second
  ```

---

##  Contributeurs

    Joyce TCHUENDEM-DOCGNE
    Augustin RENAUD
    Lucas DOUBLET
    Pépé Emmanuel LAMAH