# Agora UI Design Style Guide

**A modern e-commerce platform with cryptocurrency payments**

This comprehensive style guide ensures consistency, modern aesthetics, user-friendliness, and a strong brand identity across the Agora platform.

---

## Table of Contents

1. [Design Principles](#i-design-principles)
2. [Color Palette](#ii-color-palette)
3. [Typography](#iii-typography)
4. [Iconography](#iv-iconography)
5. [Layout & Spacing](#v-layout--spacing)
6. [Component Styling](#vi-component-styling)
7. [Transitions & Animations](#vii-transitions--animations)
8. [E-commerce Elements](#viii-e-commerce-elements)
9. [Responsive Design](#ix-responsive-design)

---

## I. Design Principles

### The "Vibe"

Our design philosophy is built on five core principles:

#### 1. **Modern & Clean**
- Minimalist aesthetic with ample whitespace
- Crisp lines and clear visual hierarchy
- Reduce cognitive load through simplicity

#### 2. **Trustworthy & Secure**
- Clear status indicators
- Robust button states and feedback
- Visual cues that convey reliability (critical for crypto platforms)
- Consistent, predictable interactions

#### 3. **Dynamic & Engaging**
- Strategic use of **Agora Green** (`#2ECC71`) for calls to action
- Interactive elements that provide immediate feedback
- Engaging micro-interactions that enhance user experience

#### 4. **Intuitive & Efficient**
- Clear information hierarchy
- Logical user flows
- Minimize user effort
- Progressive disclosure of information

#### 5. **Accessible**
- WCAG AA compliant contrast ratios
- Legible typography at all sizes
- Clear focus states
- Keyboard navigation support
- Screen reader friendly

---

## II. Color Palette

### Brand Colors

**Primary Accent (Agora Green)**
- Default: `#2ECC71`
- CSS Variable: `var(--color-agora-green)`
- Dark variant: `#27AE60` (CSS: `var(--color-agora-green-dark)`)
- Usage: Primary CTAs, active states, links, success indicators

**Dark Background (Primary Dark)**
- Value: `#1A202C`
- CSS Variable: `var(--color-agora-dark-bg)`
- Usage: Footer backgrounds, dark mode surfaces

**Light Text/Elements (Agora White)**
- Value: `#FFFFFF`
- CSS Variable: `var(--color-agora-white)`
- Usage: Text on dark backgrounds, button text on primary buttons

### Neutral Palette

#### Light Mode
- `--color-background-primary`: `#F9FAFB` - Main page background
- `--color-background-secondary`: `#FFFFFF` - Card/panel backgrounds
- `--color-text-primary`: `#1A202C` - Primary text color
- `--color-text-secondary`: `#4A5568` - Secondary text, captions
- `--color-border`: `#E2E8F0` - Borders, dividers
- `--color-placeholder`: `#A0AEC0` - Input placeholders

#### Dark Mode
- `--color-background-primary`: `#1A202C` - Main page background
- `--color-background-secondary`: `#2D3748` - Card/panel backgrounds
- `--color-text-primary`: `#E2E8F0` - Primary text color
- `--color-text-secondary`: `#A0AEC0` - Secondary text, captions
- `--color-border`: `#4A5568` - Borders, dividers
- `--color-placeholder`: `#718096` - Input placeholders

### Semantic Colors

Status and feedback colors that work in both light and dark modes:

- **Success**: `#4CAF50` - `var(--color-success)`
  - Usage: Success messages, positive actions, completed states
- **Warning**: `#FFC107` - `var(--color-warning)`
  - Usage: Warnings, caution messages, pending states
- **Error**: `#EF4444` - `var(--color-error)`
  - Usage: Error messages, destructive actions, validation errors
- **Info**: `#2196F3` - `var(--color-info)`
  - Usage: Informational messages, neutral notifications

---

## III. Typography

### Font Family

**Primary Font: Inter**
- Loaded via Next.js: `var(--font-inter)`
- Fallback stack: `system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, "Noto Sans", sans-serif, "Apple Color Emoji", "Segoe UI Emoji", "Segoe UI Symbol", "Noto Color Emoji"`
- CSS Variable: `var(--font-family-base)`

Inter provides excellent readability at all sizes and supports a wide range of languages.

### Font Sizing

Responsive typography scale using `rem` units:

#### Headings
- **H1 (Page Title)**: `2.5rem` (`40px`), `font-weight: 700` (Bold)
  - CSS Variable: `var(--font-size-4xl)`
  - Line height: `1.2`
- **H2 (Section Title)**: `2rem` (`32px`), `font-weight: 600` (Semi-Bold)
  - CSS Variable: `var(--font-size-3xl)`
  - Line height: `1.2`
- **H3 (Card/Sub-section Title)**: `1.5rem` (`24px`), `font-weight: 600`
  - CSS Variable: `var(--font-size-2xl)`
  - Line height: `1.2`
- **H4 (Product Name/Small Title)**: `1.25rem` (`20px`), `font-weight: 500` (Medium)
  - CSS Variable: `var(--font-size-xl)`
  - Line height: `1.3`

#### Body Text
- **Body Large**: `1.125rem` (`18px`), `font-weight: 400` (Regular)
  - CSS Variable: `var(--font-size-lg)`
  - Usage: Long descriptions, hero text, important paragraphs
- **Body Regular**: `1rem` (`16px`), `font-weight: 400`
  - CSS Variable: `var(--font-size-base)`
  - Usage: Standard paragraph text, most UI content
- **Body Small**: `0.875rem` (`14px`), `font-weight: 400`
  - CSS Variable: `var(--font-size-sm)`
  - Usage: Captions, labels, helper text, legal text
- **Body Extra Small**: `0.75rem` (`12px`), `font-weight: 400`
  - CSS Variable: `var(--font-size-xs)`
  - Usage: Fine print, timestamps, metadata

#### Buttons/Links
- **Standard**: `1rem` (`16px`), `font-weight: 500`
- **Small**: `0.875rem` (`14px`), `font-weight: 500`

### Typography Properties

- **Line Height**: 
  - Body text: `1.5`
  - Headings: `1.2` to `1.3` (tighter for visual hierarchy)
- **Letter Spacing**: 
  - Headings: `0` or slightly condensed (`-0.02em`)
  - Body text: `0.01em` for improved readability

### Example Usage

```tsx
// Headings
<h1 className="text-[var(--font-size-4xl)] font-bold leading-tight">
  Welcome to Agora
</h1>

<h2 className="text-[var(--font-size-3xl)] font-semibold leading-tight">
  Featured Products
</h2>

// Body text
<p className="text-[var(--font-size-base)] leading-relaxed text-[var(--color-text-secondary)]">
  Discover amazing products and pay with cryptocurrency.
</p>

// Small text
<span className="text-[var(--font-size-sm)] text-[var(--color-text-secondary)]">
  Last updated 2 hours ago
</span>
```

---

## IV. Iconography

### Style Guidelines

- **Style**: Modern line icons with consistent stroke weight
- **Library**: Heroicons or Feather Icons (SVG format)
- **Stroke Width**: `2px` for standard icons, `1.5px` for smaller icons

### Colors

Icons should inherit text color by default using `currentColor`:

```tsx
<svg className="w-5 h-5 text-[var(--color-text-primary)]" fill="none" stroke="currentColor">
  {/* icon paths */}
</svg>
```

For emphasis or accent:
- Use `var(--color-agora-green)` for interactive or highlighted icons
- Use `var(--color-text-secondary)` for subtle, decorative icons

### Sizes

Standard icon sizes for consistency:

- **Extra Small**: `12px` (0.75rem) - Fine UI details
- **Small**: `16px` (1rem) - Inline with small text
- **Medium**: `20px` (1.25rem) - Default size, buttons
- **Large**: `24px` (1.5rem) - Emphasized icons, headers
- **Extra Large**: `32px` (2rem) - Hero sections, feature icons

### Usage Examples

```tsx
// Standard icon in button
<button className="flex items-center gap-2">
  <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 4v16m8-8H4" />
  </svg>
  Add to Cart
</button>

// Accent icon
<svg className="w-6 h-6 text-[var(--color-agora-green)]" fill="none" stroke="currentColor">
  {/* icon paths */}
</svg>

// Decorative icon
<svg className="w-4 h-4 text-[var(--color-text-secondary)]" fill="none" stroke="currentColor">
  {/* icon paths */}
</svg>
```

---

## V. Layout & Spacing

### Grid System

- **Base**: 12-column grid for consistent alignment
- **Container Max Width**: `1280px` (can extend to `1440px` for large screens)
- **Container Padding**: Responsive (see responsive section)

### Spacing Scale

Based on `4px` increments for consistency:

- `--spacing-xs`: `4px` - Tight spacing, icon padding
- `--spacing-sm`: `8px` - Small gaps, tight groupings
- `--spacing-md`: `16px` - Standard spacing between elements
- `--spacing-lg`: `24px` - Section spacing, card padding
- `--spacing-xl`: `32px` - Large gaps, page sections
- `--spacing-2xl`: `48px` - Extra large spacing, major sections

### Usage

Use spacing variables consistently:

```tsx
// Padding
<div className="p-[var(--spacing-lg)]">

// Margin
<div className="mb-[var(--spacing-md)]">

// Gap (flexbox/grid)
<div className="flex gap-[var(--spacing-md)]">

// Tailwind spacing (equivalent)
<div className="p-6"> {/* 24px = spacing-lg */}
<div className="mb-4"> {/* 16px = spacing-md */}
<div className="gap-2"> {/* 8px = spacing-sm */}
```

### Whitespace Guidelines

- **Ample whitespace** between sections reduces cognitive load
- Use `spacing-lg` to `spacing-2xl` between major sections
- Use `spacing-sm` to `spacing-md` between related elements
- Cards and panels should have internal padding of at least `spacing-lg`

### Max Widths

- **Main Content**: `1280px` centered (large screens)
- **Narrow Content**: `768px` (articles, forms)
- **Wide Content**: `1440px` (full-width hero sections)

---

## VI. Component Styling

### A. Buttons

#### Primary Button (CTA)

The main call-to-action button using Agora Green.

**Styling:**
- Background: `var(--color-agora-green)` (`#2ECC71`)
- Text: `var(--color-agora-white)` (`#FFFFFF`)
- Border: `none`
- Padding: `12px 24px` (`var(--spacing-sm) var(--spacing-lg)`)
- Border Radius: `6px` (`var(--radius-md)`)
- Font: `1rem` (`16px`), `font-weight: 500`
- Min Height: `44px` (touch-friendly)
- Transition: `all 0.2s ease-in-out`

**States:**
- **Hover**: `background-color: #27AE60` (darker green), subtle shadow
- **Active**: `background-color: #1F8D4F` (even darker)
- **Disabled**: `background-color: var(--color-border)`, `color: var(--color-text-secondary)`, `opacity: 0.5`, `cursor: not-allowed`

**CSS Classes:**
```css
.btn-primary {
  background-color: var(--color-agora-green);
  color: var(--color-agora-white);
  /* ... additional styles */
}
```

**Example:**
```tsx
<button className="px-6 py-3 text-base font-medium text-white bg-[var(--color-agora-green)] rounded-lg hover:bg-[var(--color-agora-green-dark)] transition-all min-h-[44px]">
  Add to Cart
</button>
```

#### Secondary Button (Outline/Ghost)

Alternative action button with outlined style.

**Styling:**
- Background: `transparent`
- Text: `var(--color-agora-green)`
- Border: `1px solid var(--color-agora-green)`
- Padding: `12px 24px`
- Border Radius: `6px`
- Hover: `background-color: rgba(46, 204, 113, 0.1)` (light green tint)
- Active: `background-color: rgba(46, 204, 113, 0.2)`

**Example:**
```tsx
<button className="px-6 py-3 text-base font-medium text-[var(--color-agora-green)] border-2 border-[var(--color-agora-green)] rounded-lg hover:bg-[rgba(46,204,113,0.1)] transition-all">
  Learn More
</button>
```

#### Tertiary Button (Text-only)

Subtle button for less prominent actions.

**Styling:**
- Background: `transparent`
- Text: `var(--color-text-primary)` or `var(--color-agora-green)` for emphasis
- Border: `none`
- Hover: `text-decoration: underline` or `color: var(--color-agora-green)`

**Example:**
```tsx
<button className="text-base font-medium text-[var(--color-text-primary)] hover:text-[var(--color-agora-green)] hover:underline transition-colors">
  Cancel
</button>
```

### B. Form Elements

#### Inputs (Text, Email, Password, Textarea)

**Styling:**
- Background: `var(--color-background-secondary)`
- Text: `var(--color-text-primary)`
- Border: `1px solid var(--color-border)`
- Border Radius: `6px` (`var(--radius-md)`)
- Padding: `10px 14px` (`var(--spacing-sm) var(--spacing-md)`)
- Font Size: `1rem` (`16px`)
- Placeholder: `var(--color-placeholder)`
- Min Height: `44px` (mobile touch-friendly)

**Focus State:**
- Border Color: `var(--color-agora-green)`
- Box Shadow: `0 0 0 3px rgba(46, 204, 113, 0.2)`

**Error State:**
- Border Color: `var(--color-error)`
- Optional: Red text helper message below input

**Example:**
```tsx
<input
  type="text"
  placeholder="Enter your name"
  className="w-full px-4 py-3 border border-[var(--color-border)] rounded-lg bg-[var(--color-background-secondary)] text-[var(--color-text-primary)] placeholder:text-[var(--color-placeholder)] focus:outline-none focus:ring-2 focus:ring-[var(--color-agora-green)] focus:border-[var(--color-agora-green)] transition-all min-h-[44px]"
/>
```

#### Labels

**Styling:**
- Font: `0.875rem` (`14px`), `font-weight: 500`
- Color: `var(--color-text-primary)`
- Placement: Always above the input
- Margin Bottom: `var(--spacing-sm)` (`8px`)

**Example:**
```tsx
<label htmlFor="email" className="block text-sm font-medium text-[var(--color-text-primary)] mb-2">
  Email Address
</label>
```

#### Checkboxes/Radio Buttons

**Styling:**
- Custom-styled to match Agora Green accent
- Size: `20px × 20px` (standard), `24px × 24px` (large)
- Checked State: `background-color: var(--color-agora-green)`, `border-color: var(--color-agora-green)`
- Unchecked State: `background-color: var(--color-background-secondary)`, `border-color: var(--color-border)`
- Border Radius: `4px` (checkboxes), `50%` (radio buttons)

**Example:**
```tsx
<input
  type="checkbox"
  className="w-5 h-5 text-[var(--color-agora-green)] border-[var(--color-border)] rounded focus:ring-2 focus:ring-[var(--color-agora-green)] cursor-pointer"
/>
```

#### Select Dropdowns

**Styling:**
- Similar to text inputs
- Custom dropdown arrow icon (SVG)
- Same focus and error states as inputs

**Example:**
```tsx
<div className="relative">
  <select className="w-full px-4 py-3 border border-[var(--color-border)] rounded-lg bg-[var(--color-background-secondary)] text-[var(--color-text-primary)] focus:outline-none focus:ring-2 focus:ring-[var(--color-agora-green)] appearance-none cursor-pointer">
    <option>Select option</option>
  </select>
  <svg className="absolute right-3 top-1/2 -translate-y-1/2 w-4 h-4 text-[var(--color-text-secondary)] pointer-events-none" fill="none" stroke="currentColor">
    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M19 9l-7 7-7-7" />
  </svg>
</div>
```

### C. Cards & Panels

**Styling:**
- Background: `var(--color-background-secondary)`
- Border: `1px solid var(--color-border)`
- Border Radius: `8px` (`var(--radius-lg)`)
- Shadow: `0px 4px 10px rgba(0, 0, 0, 0.05)` (`var(--shadow-sm)` to `var(--shadow-md)`)
- Padding: `var(--spacing-lg)` (`24px`) to `var(--spacing-xl)` (`32px`)

**Hover State (if interactive):**
- Shadow: Slightly elevated (`var(--shadow-md)`)
- Optional: Slight transform (`translateY(-2px)`)

**Usage:** Product cards, login/signup forms, dashboard widgets, content panels

**Example:**
```tsx
<div className="bg-[var(--color-background-secondary)] border border-[var(--color-border)] rounded-lg shadow-sm p-6 hover:shadow-md transition-all">
  <h3 className="text-xl font-semibold mb-2">Card Title</h3>
  <p className="text-[var(--color-text-secondary)]">Card content goes here.</p>
</div>
```

### D. Navigation

#### Header

**Styling:**
- Background: `var(--color-background-secondary)`
- Border: `1px solid var(--color-border)` (bottom border)
- Shadow: Subtle `0px 2px 4px rgba(0, 0, 0, 0.03)` (`var(--shadow-sm)`)
- Height: `64px` (desktop), `56px` (mobile)
- Sticky: `position: sticky`, `top: 0`, `z-index: 50`

**Logo:**
- Left-aligned
- Height: `32px` (desktop), `28px` (mobile)

**Links:**
- Font: `0.875rem` (`14px`), `font-weight: 500`
- Color: `var(--color-text-primary)`
- Active Link: `color: var(--color-agora-green)`, optional `border-bottom: 2px solid var(--color-agora-green)`
- Hover: `color: var(--color-agora-green)`

**Example:**
```tsx
<header className="sticky top-0 z-50 w-full border-b border-[var(--color-border)] bg-[var(--color-background-secondary)] backdrop-blur-sm">
  <div className="container mx-auto px-4">
    <div className="flex h-16 items-center justify-between">
      {/* Logo */}
      <Link href="/">Logo</Link>
      
      {/* Navigation */}
      <nav className="flex gap-6">
        <Link className="text-sm font-medium text-[var(--color-text-primary)] hover:text-[var(--color-agora-green)] transition-colors">
          Categories
        </Link>
      </nav>
    </div>
  </div>
</header>
```

#### Footer

**Styling:**
- Background: `var(--color-agora-dark-bg)` (`#1A202C`) - Always dark for contrast
- Text: `var(--color-text-secondary-dark)` (`#A0AEC0`)
- Links: `var(--color-text-primary-dark)` (`#E2E8F0`), hover: `color: var(--color-agora-green)`
- Padding: `var(--spacing-xl)` (`32px`)

**Content:** Copyright, legal links, social media icons, brief description

**Example:**
```tsx
<footer className="bg-[var(--color-agora-dark-bg)] text-[var(--color-text-secondary-dark)] py-8">
  <div className="container mx-auto px-4">
    {/* Footer content */}
  </div>
</footer>
```

### E. Alerts & Notifications

**Base Styling:**
- Padding: `12px 16px` (`var(--spacing-sm) var(--spacing-md)`)
- Border Radius: `4px` (`var(--radius-sm)`)
- Border Left: `4px solid` (color varies by type)
- Icon: Small icon (16px-20px) on the left
- Text: Body small size
- Close Button: Optional, right-aligned

**Types:**

**Success:**
- Background: `rgba(76, 175, 80, 0.1)`
- Color: `var(--color-success)`
- Border: `4px solid var(--color-success)`

**Error:**
- Background: `rgba(239, 68, 68, 0.1)`
- Color: `var(--color-error)`
- Border: `4px solid var(--color-error)`

**Warning:**
- Background: `rgba(255, 193, 7, 0.1)`
- Color: `var(--color-warning)`
- Border: `4px solid var(--color-warning)`

**Info:**
- Background: `rgba(33, 150, 243, 0.1)`
- Color: `var(--color-info)`
- Border: `4px solid var(--color-info)`

**Example:**
```tsx
<div className="p-4 rounded bg-red-50 dark:bg-red-900/20 border-l-4 border-[var(--color-error)]">
  <div className="flex items-start gap-3">
    <svg className="w-5 h-5 text-[var(--color-error)] flex-shrink-0" fill="none" stroke="currentColor">
      {/* error icon */}
    </svg>
    <p className="text-sm text-[var(--color-error)]">Error message here</p>
  </div>
</div>
```

### F. Modals & Dialogs

**Overlay:**
- Background: `rgba(0, 0, 0, 0.6)` (dark, semi-transparent)
- Backdrop blur: Optional `backdrop-blur-sm`

**Modal Container:**
- Background: `var(--color-background-secondary)`
- Border Radius: `8px` (`var(--radius-lg)`)
- Shadow: Prominent `0px 10px 20px rgba(0, 0, 0, 0.1)` (`var(--shadow-lg)`)
- Max Width: `500px` (standard), `800px` (large)
- Padding: `var(--spacing-xl)` (`32px`)

**Close Button:**
- Icon-based (X icon)
- Color: `var(--color-text-secondary)`
- Position: Top-right corner
- Size: `24px × 24px`

**Example:**
```tsx
<div className="fixed inset-0 bg-black/60 backdrop-blur-sm flex items-center justify-center z-50">
  <div className="bg-[var(--color-background-secondary)] rounded-lg shadow-lg max-w-md w-full mx-4 p-8 relative">
    <button className="absolute top-4 right-4 text-[var(--color-text-secondary)] hover:text-[var(--color-text-primary)]">
      {/* Close icon */}
    </button>
    {/* Modal content */}
  </div>
</div>
```

---

## VII. Transitions & Animations

### Standard Transitions

**Interactive Elements:**
```css
transition: all 0.2s ease-in-out;
```

Applied to: buttons, links, inputs, cards (hover states)

**CSS Variables:**
- `--transition-fast`: `150ms ease`
- `--transition-base`: `200ms ease`
- `--transition-slow`: `300ms ease`

### Animation Guidelines

- **Subtle & Purposeful**: Animations should enhance usability, not distract
- **Performance**: Use CSS transforms and opacity for smooth 60fps animations
- **Duration**: Keep animations under `300ms` for UI interactions

### Common Animations

**Fade In:**
```css
@keyframes fadeIn {
  from { opacity: 0; }
  to { opacity: 1; }
}
```

**Slide In:**
```css
@keyframes slideIn {
  from { transform: translateY(-10px); opacity: 0; }
  to { transform: translateY(0); opacity: 1; }
}
```

**Loading Spinner:**
- Simple, branded spinner
- Color: `var(--color-agora-green)`
- Size: `24px` to `40px`

**Example:**
```tsx
<div className="animate-spin h-6 w-6 border-2 border-[var(--color-agora-green)] border-t-transparent rounded-full" />
```

---

## VIII. E-commerce Elements

### Product Images

- **Aspect Ratio**: Consistent across product listings (e.g., `1:1` for square, `4:3` for landscape)
- **Quality**: Always high-resolution, optimized for web
- **Lazy Loading**: Implement for performance
- **Placeholder**: Skeleton or blur placeholder while loading

### Ratings

**Star Icons:**
- Filled: `var(--color-warning)` (`#FFC107`)
- Empty: `var(--color-border)` (light) or `#E0E0E0` (dark)
- Size: `16px` to `20px`

**Example:**
```tsx
<div className="flex items-center gap-1">
  {[1, 2, 3, 4, 5].map((star) => (
    <svg key={star} className="w-5 h-5 text-[var(--color-warning)]" fill="currentColor">
      {/* star icon */}
    </svg>
  ))}
  <span className="text-sm text-[var(--color-text-secondary)] ml-2">(24 reviews)</span>
</div>
```

### Price Display

**Styling:**
- **Primary Price**: H4 or Body Large text, bold
- **Crypto Icon**: Small icon next to amount
- **Fiat Estimate**: Smaller, secondary text below (e.g., "$120.00 USD")

**Example:**
```tsx
<div className="flex flex-col">
  <div className="flex items-center gap-2">
    <span className="text-2xl font-bold">0.05</span>
    <span className="text-lg font-medium">ETH</span>
  </div>
  <span className="text-sm text-[var(--color-text-secondary)]">≈ $120.00 USD</span>
</div>
```

### Tags/Badges

**Styling:**
- Font: Body Small (`0.875rem`)
- Padding: `4px 8px` (`var(--spacing-xs) var(--spacing-sm)`)
- Border Radius: `9999px` (pill shape)
- Font Weight: `500`

**Types:**
- **New**: `background: var(--color-agora-green)`, `color: var(--color-agora-white)`
- **Sale**: `background: var(--color-error)`, `color: var(--color-agora-white)`
- **In Stock**: `background: rgba(76, 175, 80, 0.1)`, `color: var(--color-success)`
- **Out of Stock**: `background: rgba(239, 68, 68, 0.1)`, `color: var(--color-error)`

**Example:**
```tsx
<span className="inline-flex items-center px-2 py-1 text-xs font-medium rounded-full bg-[var(--color-agora-green)] text-white">
  New
</span>
```

### Empty States

**Styling:**
- Icon/Illustration: Large (64px-96px), muted color
- Message: H3 or H4 heading
- Description: Body Regular text, secondary color
- CTA: Primary button

**Example:**
```tsx
<div className="text-center py-12">
  <svg className="w-24 h-24 mx-auto mb-4 text-[var(--color-text-secondary)]">
    {/* empty state icon */}
  </svg>
  <h3 className="text-xl font-semibold mb-2">No items found</h3>
  <p className="text-[var(--color-text-secondary)] mb-6">
    Start adding items to your cart.
  </p>
  <button className="btn-primary">Browse Products</button>
</div>
```

---

## IX. Responsive Design

### Mobile-First Approach

Design for small screens first, then progressively enhance for larger screens.

### Breakpoints

Standard breakpoints (matching Tailwind CSS):

- **sm**: `640px` - Small tablets, large phones
- **md**: `768px` - Tablets
- **lg**: `1024px` - Small desktops, laptops
- **xl**: `1280px` - Desktops
- **2xl**: `1536px` - Large desktops

### Responsive Typography

**Mobile (< 640px):**
- H1: `1.875rem` (`30px`) - Reduced from desktop
- H2: `1.5rem` (`24px`)
- H3: `1.25rem` (`20px`)
- Body: Remains `1rem` (`16px`)

### Touch Targets

Ensure all interactive elements meet minimum touch target size:

- **Minimum Size**: `44px × 44px` (Apple HIG standard)
- **Spacing**: At least `8px` between touch targets
- **Font Size**: Minimum `16px` for inputs (prevents iOS zoom)

### Layout Patterns

**Grid System:**
- Mobile: 1 column
- Tablet: 2-3 columns
- Desktop: 3-4 columns
- Large Desktop: 4-6 columns

**Example:**
```tsx
<div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
  {/* Product cards */}
</div>
```

**Navigation:**
- Mobile: Hamburger menu, collapsible navigation
- Desktop: Horizontal navigation bar

**Forms:**
- Mobile: Full-width inputs, stacked labels
- Desktop: Can use 2-column layouts for related fields

### Container Widths

```tsx
// Standard container
<div className="container mx-auto px-4 sm:px-6 lg:px-8 max-w-7xl">
  {/* Content */}
</div>

// Narrow container (forms, articles)
<div className="container mx-auto px-4 max-w-2xl">
  {/* Content */}
</div>
```

---

## Implementation Notes

### CSS Variables Reference

All design tokens are defined in `app/theme.css` as CSS custom properties:

- **Colors**: `var(--color-agora-green)`, `var(--color-text-primary)`, etc.
- **Spacing**: `var(--spacing-md)`, `var(--spacing-lg)`, etc.
- **Typography**: `var(--font-size-base)`, `var(--font-family-base)`, etc.
- **Shadows**: `var(--shadow-sm)`, `var(--shadow-md)`, etc.
- **Border Radius**: `var(--radius-md)`, `var(--radius-lg)`, etc.
- **Transitions**: `var(--transition-base)`, etc.

### Using Tailwind with CSS Variables

Agora uses Tailwind CSS with CSS variables for theming:

```tsx
// Background color
className="bg-[var(--color-agora-green)]"

// Text color
className="text-[var(--color-text-primary)]"

// Border
className="border-[var(--color-border)]"

// Spacing
className="p-[var(--spacing-lg)]"
```

### Dark Mode

The design system automatically adapts to dark mode via CSS variable overrides in `app/theme.css`. Components using CSS variables will automatically switch themes.

---

## Best Practices

1. **Consistency**: Always use design tokens (CSS variables) instead of hardcoded values
2. **Accessibility**: Ensure sufficient color contrast (WCAG AA minimum)
3. **Performance**: Optimize images, use lazy loading, minimize animations
4. **Responsive**: Test on multiple screen sizes and devices
5. **Touch-Friendly**: Maintain minimum `44px` touch targets on mobile
6. **Loading States**: Always provide loading indicators for async operations
7. **Error Handling**: Show clear, actionable error messages
8. **Empty States**: Design helpful empty states that guide users

---

## Resources

- **Theme CSS**: `app/theme.css`
- **Global Styles**: `app/globals.css`
- **Component Examples**: See `components/RegisterForm.tsx`, `components/Header.tsx`
- **Theme Context**: `contexts/ThemeContext.tsx`

---

**Last Updated**: 2024

**Version**: 1.0

