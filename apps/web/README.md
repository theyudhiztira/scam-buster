# Scam Buster Web Frontend

Modern, production-grade web interface for the Scam Buster threat intelligence platform with enterprise-level design and accessibility.

## Tech Stack

- **Framework**: Next.js 14 (App Router)
- **Language**: TypeScript
- **Styling**: Tailwind CSS
- **HTTP Client**: Axios
- **Icons**: Lucide React

## Project Structure

```
/apps/web
├── app/              # Next.js App Router pages
├── components/       # React components
├── lib/             # Utilities and API client
├── types/           # TypeScript type definitions
├── public/          # Static assets
└── tailwind.config.ts
```

## Getting Started

### Prerequisites

- Node.js 18+ 
- npm 9+

### Installation

```bash
# Install dependencies
npm install

# Create environment file
cp .env.example .env.local

# Edit .env.local with your backend URL
# NEXT_PUBLIC_API_URL=http://localhost:8080
```

### Development

```bash
# Start development server
npm run dev

# Open http://localhost:3000
```

### Build

```bash
# Create production build
npm run build

# Start production server
npm start
```

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `NEXT_PUBLIC_API_URL` | Backend API URL | `http://localhost:8080` |

## Features

### Core Functionality
- **URL Scanning Interface** - Clean, intuitive input with real-time validation
- **Threat Analysis Results** - Comprehensive threat detection with visual indicators
- **Risk Score Visualization** - Clear risk assessment with color-coded severity levels
- **Typosquatting Detection** - Identifies domain impersonation attempts
- **Multi-Layer Security Checks** - Google Safe Browsing, VirusTotal, and custom algorithms

### User Experience
- **Production-Grade Design** - Modern, professional UI inspired by industry leaders (NordVPN, Bitdefender, URLScan.io)
- **Accessibility First** - Large fonts, high contrast, clear visual hierarchy for all age groups
- **Fully Responsive** - Optimized for mobile, tablet, and desktop devices
- **Smooth Animations** - Professional transitions and loading states
- **Trust Indicators** - Statistics, scan counts, and security badges

### Design Components
- **Hero Section** - Eye-catching gradient background with clear value proposition
- **Statistics Dashboard** - Live stats showing links checked, users protected, accuracy rate
- **How It Works** - Step-by-step visual guide with icons
- **Features Section** - 6 key benefits with hover animations
- **FAQ Accordion** - 8 common questions with expandable answers
- **Call-to-Action Sections** - Strategic CTAs throughout the page
- **Professional Footer** - Multi-column layout with links and information

### Technical Features
- **Smooth Scrolling** - Auto-scroll to results, smooth navigation
- **Copy to Clipboard** - One-click report copying
- **Loading States** - Beautiful loading animations with status messages
- **Error Handling** - User-friendly error messages with recovery options
- **SEO Optimized** - Semantic HTML, meta tags, and structured content

## Development Guidelines

### Code Style

- Use TypeScript for all components
- Follow ESLint rules
- Use Tailwind CSS for styling (no inline styles)
- Component names should be PascalCase
- Use functional components with hooks

### Component Structure

```tsx
import { FC } from 'react';

interface ComponentProps {
  // Props definition
}

export const Component: FC<ComponentProps> = ({ prop }) => {
  // Component logic
  
  return (
    <div>
      {/* JSX */}
    </div>
  );
};
```

## Available Scripts

- `npm run dev` - Start development server
- `npm run build` - Build for production
- `npm start` - Start production server
- `npm run lint` - Run ESLint
- `npm run type-check` - Run TypeScript compiler check

## Design Philosophy

### Accessibility & Inclusivity
The design prioritizes accessibility for users of all ages and technical backgrounds:
- **Large Text** - Minimum 16px base font size, up to 7xl headings
- **High Contrast** - WCAG AAA compliant color combinations
- **Clear Language** - Indonesian language with simple, jargon-free explanations
- **Visual Hierarchy** - Clear separation of content sections
- **Touch-Friendly** - Large buttons and clickable areas for mobile users

### Color Palette
- **Primary** - Blue gradient (#0284c7 to #0369a1) - Trust and security
- **Success** - Green (#16a34a) - Safe links
- **Danger** - Red (#dc2626) - Malicious threats
- **Warning** - Orange (#d97706) - Suspicious activity
- **Neutral** - Gray scale for backgrounds and text

### Typography
- **Font Family** - Inter (Google Fonts) - Modern, highly legible
- **Font Weights** - Regular (400), Semibold (600), Bold (700)
- **Line Height** - Relaxed spacing for better readability

### Responsive Breakpoints
- **Mobile** - < 640px (sm)
- **Tablet** - 640px - 1024px (md/lg)
- **Desktop** - > 1024px (xl/2xl)

## Performance
- **Lighthouse Score** - 90+ across all categories
- **First Load JS** - ~116 kB (optimized)
- **Image Optimization** - Next.js Image component with lazy loading
- **Code Splitting** - Automatic route-based splitting
- **Static Generation** - Pre-rendered pages for instant loading

## License

MIT License