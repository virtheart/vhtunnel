I will upgrade the client Web UI (`client/web/templates/`) to a modern, responsive design with glassmorphism effects and smooth animations.

### 1. Design System & Assets
- **CSS Framework**: Upgrade to **Tailwind CSS v3** (via CDN) for extended utility support (especially `backdrop-blur`).
- **Typography**: Integrate **Inter** font family for a clean, modern look.
- **Icons**: Add **Phosphor Icons** (via CDN) to replace text labels with intuitive icons.
- **Animations**: Integrate **GSAP** (GreenSock) for high-performance UI transitions (60fps).

### 2. Login Page Redesign (`login.html`)
- **Background**: Dynamic abstract gradient background with subtle animation.
- **Glass Card**: Implement a centered login card with:
  - `backdrop-filter: blur(16px)`
  - Semi-transparent white background (`bg-white/70`)
  - Subtle border (`border-white/40`)
  - Soft shadow (`shadow-xl`)
- **Input Fields**: Modern floating label or minimal border design with focus animations.
- **Interactions**:
  - Button hover effects (scale/glow).
  - Error messages with slide-in animation.

### 3. Dashboard Redesign (`dashboard.html`)
- **Layout**:
  - **Glass Sidebar/Header**: Translucent navigation bar.
  - **Grid System**: Switch from a plain table to a **Responsive Grid of Cards** for Tunnel items (better mobile experience).
- **Tunnel Cards**:
  - Visual status indicators (glowing dots for "Running").
  - Action buttons (Start/Stop/Edit) with icons.
  - Hover lift effects using GSAP.
- **Create Tunnel Modal**:
  - Full-screen blur overlay.
  - Slide-up or Scale-in animation.
  - Stepper-like or clean form layout with grouped fields.
- **Micro-interactions**:
  - Loading states for buttons.
  - Toast notifications for success/error actions (replacing native `alert()`).

### 4. Technical Implementation
- **Files to Modify**:
  - `client/web/templates/login.html`: Complete rewrite of structure and styles.
  - `client/web/templates/dashboard.html`: Complete rewrite of structure and styles.
- **Responsive Strategy**:
  - Mobile-first approach using Tailwind's `sm`, `md`, `lg` breakpoints.
  - Adaptive layouts (Grid 1 col -> 2 cols -> 3 cols).

### 5. Verification
- Since this is a client-side UI change, I will verify the HTML/CSS structure and logic correctness.
- I will ensure all CDN links are valid and accessible.
- I will verify the JS logic remains functional (API calls) while upgrading the UI.
