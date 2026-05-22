export type AppRoute =
  | {
      name: 'home';
    }
  | {
      name: 'workflow';
      workflowId: string;
    };

export function createWorkflowPath(workflowId: string): string {
  return `/workflows/${encodeURIComponent(workflowId)}`;
}

export function parseAppRoute(pathname: string): AppRoute {
  const match = /^\/workflows\/([^/]+)\/?$/.exec(pathname);
  if (!match) {
    return { name: 'home' };
  }

  return {
    name: 'workflow',
    workflowId: decodeURIComponent(match[1]),
  };
}
