# Ce que le jeu fait réviser

Les 37 objectifs officiels de l'examen **Terraform Associate (004)**, relevés le 23 décembre 2026 sur
<https://developer.hashicorp.com/terraform/tutorials/certification-004/associate-review-004>.

Chaque ligne dit où l'objectif se pratique et par quel geste. `node outils/couverture.mjs` vérifie que cette liste et
celle du jeu disent la même chose. L'examen teste Terraform 1.12 ; le jeu lance le Terraform installé dans WSL (1.16.6 ici).

| Objectif | Où | Ce que tu fais |
|---|---|---|
| **1a** Dire ce qu'est l'IaC | 08:04 | Un environnement supprimé dans la nuit renaît d'un dossier de code |
| **1b** Avantages de l'IaC | 08:52 | Le même code monte un second environnement, identique, à côté du premier |
| **1c** Multicloud, hybride, tout service | 11:20 | Un pare-feu, deux hyperviseurs et Azure dans un seul plan |
| **2a** Installer et versionner les fournisseurs | 08:04, 15:31 | `required_providers`, `~>`, `init -upgrade`, lire et tenir `.terraform.lock.hcl` |
| **2b** Comment Terraform utilise les fournisseurs | 08:04, 11:20, 17:18 | Installer, configurer, puis lire dans les journaux l'appel que le fournisseur envoie |
| **2c** Plusieurs fournisseurs | 11:20, 13:52 | `alias`, `provider = rempart.south`, Vault à côté des autres |
| **2d** Rôle de l'état | 08:31, 08:52, 10:40, 11:50, 17:05 | Le lire, le comparer au réel, voir deux états séparés |
| **3a** Cycle de travail | 08:04 | Écrire, planifier, appliquer, toute la journée |
| **3b** `init` | 08:04, 11:50 | Premier `init`, puis après chaque changement de module, fournisseur ou backend |
| **3c** `validate` | 08:04 | Suivre ses erreurs une par une jusqu'au vert |
| **3d** `plan` | 08:31, 09:20, 10:40, 14:15, 17:34, 18:40 | `-out`, `-refresh-only`, `-destroy`, lire `~`, `-/+`, `+/-` avant de dire yes |
| **3e** `apply` | 08:31, 12:06, 17:34 | Appliquer un plan gardé, reprendre après un apply interrompu |
| **3f** `destroy` | 18:40 | Tout détruire, sauf ce qui doit rester |
| **3g** `fmt` | 08:04 | Remettre le code au format standard |
| **4a** `resource` et `data` | 10:02 | Lire un groupe de ressources existant au lieu d'en créer un |
| **4b** Références entre ressources | 08:31, 09:48, 10:02 | Relier plan, application, règles |
| **4c** Variables et sorties | 08:31, 08:52, 09:48, 10:02, 13:30, 16:10 | `auto.tfvars` contre `tfvars`, `-var` (ou `TF_VAR_`), `output -raw` ou `-json` d'une sortie masquée |
| **4d** Types complexes | 09:20, 09:48, 10:02 | `set`, `map(object)`, listes |
| **4e** Expressions et fonctions | 09:20, 09:48, 10:02, 14:45 | `for`, `element`, `toset`, `cidrsubnet`, `for_each`, `count`, `dynamic` |
| **4f** Dépendances | 11:20, 17:34, 18:40 | `depends_on`, `terraform graph`, `create_before_destroy`, `prevent_destroy` |
| **4g** Conditions personnalisées | 10:24 | `validation`, `precondition`, `postcondition`, `check` |
| **4h** Données sensibles, Vault | 13:30, 13:52, 14:15 | `sensitive`, `ephemeral`, argument write-only et sa version |
| **5a** Sources de modules | 14:45, 15:12 | Chemin local, registre privé |
| **5b** Portée des variables | 14:45 | Entrées et sorties du module, rien d'autre ne passe |
| **5c** Utiliser un module | 14:45, 15:12 | L'appeler avec `for_each`, lire ses sorties |
| **5d** Versions de modules | 15:12, 15:31 | Contraindre, monter d'une version sans casser |
| **6a** Backend local | 08:52, 11:50 | Trouver l'état sur le disque, espaces de travail locaux |
| **6b** Verrouillage | 12:06 | Un verrou oublié : vérifier à qui il est, puis `force-unlock` |
| **6c** État distant, bloc `backend` | 11:50, 12:21 | `backend`, `-migrate-state`, `-reconfigure`, configuration partielle |
| **6d** Dérive et état | 09:20, 10:40, 14:45, 16:42, 17:49, 18:40 | `-refresh-only`, `moved`, `removed`, `state rm`, évaluations de santé |
| **7a** Importer l'existant | 11:02 | Bloc `import`, `-generate-config-out`, puis plan vide |
| **7b** Lire l'état en ligne de commande | 09:20, 11:02, 12:21, 13:30, 17:05, 17:49 | `state list`, `state show`, `state pull`, `show` |
| **7c** Journaux détaillés | 17:18 | `TF_LOG`, `TF_LOG_PATH` pour trouver qui bloque |
| **8a** Créer avec HCP Terraform | 15:50, 16:10, 16:28, 16:55 | Runs lancés en ligne de commande, par Git, puis par un agent |
| **8b** Collaboration et gouvernance | 16:10, 16:28, 16:42 | Politique stricte et politique que l'on peut outrepasser, équipes, droits |
| **8c** Espaces de travail et projets | 15:50, 16:42, 16:55 | Projet, variables, déclencheurs, modes d'exécution |
| **8d** Intégrer HCP Terraform | 15:50, 16:10, 16:28, 16:55 | `terraform login`, bloc `cloud`, dépôt relié |

## Ce qui n'est que lu ou simulé

- **1a et 1b** sont des idées : le jeu les fait vivre, l'examen demande aussi de savoir les dire.
- **HCP Terraform, Vault, Azure, le pare-feu et l'hyperviseur sont simulés.** Les écrans sont plus simples que les vrais.
  Terraform, lui, est le vrai : ses messages d'erreur sont les siens.
- `terraform init` affiche ici un avertissement « Incomplete lock file information ». Il est vrai, et vient de ce que les
  fournisseurs simulés sont pris dans un dossier local, pas dans le registre public.
