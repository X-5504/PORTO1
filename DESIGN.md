# Design System: OVERTAKE

## 1. Core Philosophy
OVERTAKE utilizes a visual language designed to convey a sense of speed, technical precision, and the premium aesthetic of underground motorsport culture.
* **Motion & Speed:** Achieved through the use of skewed elements on buttons and badges.
* **Technical Precision:** Displayed via grid-patterned backgrounds, monospace/dashboard-style typography, and telemetry data interfaces.
* **Premium Dark Mode:** The UI refrains from using absolute black or white for backgrounds, opting instead for dark grays with carefully tuned contrast so that neon accents (red and lime green) appear to glow.

---

## 2. Design Tokens (Color Palette)
The color palette uses a custom system that is extended within the Tailwind configuration.

### Primary Accents (Aggressive/Speed)
Used for main actions, warnings, and high-speed elements.
* **`primary-container`** (`#ff535b`): An aggressive red for Call to Action (CTA) buttons and glow effects.
* **`primary`** (`#ffb3b1`): A pale/pastel pinkish-red for highlighted text or badges.
* **`on-primary`** (`#680011`): A dark contrast color for text placed over primary red backgrounds.

### Secondary Accents (Tech/Telemetry)
Used for positive metrics, verified statuses, and balancing visual elements.
* **`secondary-fixed` / `secondary-container`** (`#d2f000`): Neon Lime/Yellow. Highly striking, providing a futuristic and technical feel.
* **`on-secondary`** (`#2c3400`): A dark contrast color for text placed over lime backgrounds.

### Surface & Background (Dark Theme)
* **`background`** (`#131313`): The main application background.
* **`surface-container-low`** (`#1c1b1b`): Background for base layers or section dividers.
* **`surface-container`** (`#201f1f`): General surface components (cards, panels).
* **`surface-variant`** (`#353534`): Secondary UI elements (like scrollbar tracks or inactive borders).
* **`on-surface`** (`#e5e2e1`): Primary text color (Off-white), reducing eye strain compared to absolute white.
* **`on-surface-variant`** (`#e4bebc`): Secondary text color (slightly grayish/reddish).

---

## 3. Typography
Uses a combination of three Google Fonts to separate visual hierarchies and functions.

| Font Family | CSS Variable / Class | Primary Usage |
| :--- | :--- | :--- |
| **Anybody** | `font-headline-*` | Headlines, speed numbers, action emphasis. Often used with italic and black variations (`font-weight: 800/900`) for a dynamic, fast-paced feel. |
| **Geist** | `font-label-*` | Tables, metrics, telemetry indicator labels, and badges. Provides a sense of precision akin to a digital instrument cluster. |
| **Inter** | `font-body-*` | Paragraph text, interface descriptions, and general UI structure to maintain readability. |

---

## 4. Visual Language & Effects

### Glassmorphism (`.glass-card`, `.glass-panel`)
Used on statistics cards and floating elements. Gives the impression of a digital interface projected onto a car's windshield (HUD).
* **Background:** `rgba(18, 18, 18, 0.8)`
* **Backdrop Filter:** `blur(12px)` to `blur(20px)`
* **Border:** `1px solid rgba(255, 255, 255, 0.05)`

### Skewed Elements (`.skew-slant`, `.skew-active`)
Extensively used on primary buttons and status badges to provide an optical illusion of forward momentum.
* **Degree:** `transform: skewX(-6deg)` or `transform: skewX(-12deg)`
* *Note:* Content inside skewed containers often needs to be unskewed (`skewX(12deg)`) so the text remains upright and legible.

### Cyber Glows
Used to emphasize active statuses or highlight main actions.
* **`glow-red`**: `box-shadow: 0 0 15px rgba(255, 83, 91, 0.3)`
* **`glow-lime`**: `box-shadow: 0 0 15px rgba(210, 240, 0, 0.2)`

### Technical Grids
Patterned backgrounds used to emphasize the engineering/telemetry vibe.
* **`.technical-grid`**: A transparent radial dot pattern (24px x 24px).
* **`.grid-pattern`**: Intersecting linear lines (20px x 20px) that resemble an automotive blueprint.

---

## 5. Component Patterns

### Top App Bar
* Fixed to the top (`fixed top-0`).
* Uses a blur effect (`backdrop-blur-xl`) with an 80% base background opacity.
* A thin bottom border (`border-white/10`) with a subtle primary (red) shadow.

### Bottom Navigation Bar
* Positioned in the bottom safe zone (especially for mobile).
* Highly transparent background (`bg-surface-container-lowest/90`) with a strong blur effect (`backdrop-blur-2xl`).
* Active icons receive a specific secondary (Lime) drop-shadow and scale down slightly (`scale-95`) upon interaction.

### Action Buttons
* **Primary Action:** Uses the `primary-container` background, bold italic text (Anybody), a skewed base shape, and emits a red glow. Features a shrinking animation when pressed (`active:scale-95`).
* **Ghost/Secondary Action:** Uses a thin border (`border-outline-variant`), transparent background, and no glow effect.

### Micro-interactions
* **Image Parallax/Float:** Profile and event cards feature subtle movement that responds to cursor placement (mouse tracking).
* **Hover States:** Images transition from grayscale to full color and scale down slightly to their original ratio (`scale-105` to `scale-100`) to provide a sharp, snapping feel on hover (especially visible in the Garage/My Rides section).