import './styles/globals.css'

import { GearSixIcon, TextboxIcon } from '@phosphor-icons/react'
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { HashRouter, Navigate, Route, Routes } from 'react-router-dom'
import { Toaster } from 'sonner'
import { Nav, NavButton, NavSpace, NavUpgrade } from './components/nav'
import { AppWindow, MainContent, TitleBar } from './components/window'
import { Renamer } from './pages/renamer'
import { Settings } from './pages/settings'
import { AboutSetting } from './pages/settings-about'
import { GeneralSetting } from './pages/settings-general'
import { RenameSetting } from './pages/settings-rename'
import { useAnimeStore } from './store/anime'
import { useConfigStore } from './store/config'

useConfigStore.getState().initConfig()

window.api.onAnalysisProgress((event) => {
  useAnimeStore.getState().applyProgressEvent(event)
})

createRoot(document.getElementById('root') as HTMLElement).render(
  <StrictMode>
    <HashRouter>
      <AppWindow>
        <Toaster
          position="top-center"
          offset={{ top: '32px' }}
          expand={true}
          gap={8}
          visibleToasts={5}
          className="flex justify-center"
        />
        <TitleBar />
        <MainContent>
          <Nav>
            <NavButton path="/" title="动画命名" icon={<TextboxIcon />} />
            <NavSpace />
            <NavUpgrade />
            <NavButton path="/settings" title="设置" icon={<GearSixIcon />} />
          </Nav>

          <Routes>
            <Route path="/" element={<Renamer />} />
            <Route path="/settings" element={<Settings />}>
              <Route index element={<Navigate to="rename" replace />} />
              <Route path="rename" element={<RenameSetting />} />
              <Route path="general" element={<GeneralSetting />} />
              <Route path="about" element={<AboutSetting />} />
            </Route>
          </Routes>
        </MainContent>
      </AppWindow>
    </HashRouter>
  </StrictMode>
)
