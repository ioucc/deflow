/**
 * Copyright (c) 2025 Bytedance Ltd. and/or its affiliates
 * SPDX-License-Identifier: MIT
 */

import { useEffect, useState } from 'react';
import { createRoot } from 'react-dom/client';
import { unstableSetCreateRoot } from '@flowgram.ai/form-materials';

import { createWorkflowPath, parseAppRoute } from './app-routing';
import { Editor } from './editor';
import { HomePage } from './home';

/**
 * React 18/19 polyfill for form-materials
 */
unstableSetCreateRoot(createRoot);

const app = createRoot(document.getElementById('root')!);

const App = () => {
  const [pathname, setPathname] = useState(() => window.location.pathname);
  const route = parseAppRoute(pathname);

  useEffect(() => {
    const handlePopState = () => {
      setPathname(window.location.pathname);
    };

    window.addEventListener('popstate', handlePopState);
    return () => window.removeEventListener('popstate', handlePopState);
  }, []);

  const navigate = (path: string) => {
    window.history.pushState(null, '', path);
    setPathname(path);
  };

  if (route.name === 'workflow') {
    return <Editor workflowId={route.workflowId} onBack={() => navigate('/')} />;
  }

  return <HomePage onOpen={(workflowId) => navigate(createWorkflowPath(workflowId))} />;
};

app.render(<App />);
