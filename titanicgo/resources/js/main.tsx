import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter } from 'react-router-dom'
import './styles/theme.css'
import App from './App.tsx'
import { ToastProvider } from './components/ui'
import { iniciarTema } from './lib/tema'

// El tema (claro u oscuro) antes de pintar nada: así no hay destello blanco al entrar en modo oscuro.
iniciarTema()

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <BrowserRouter>
      <ToastProvider>
        <App />
      </ToastProvider>
    </BrowserRouter>
  </StrictMode>,
)
