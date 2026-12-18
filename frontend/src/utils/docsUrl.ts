/** Public documentation for the Community Edition. */
export const DOCS_BASE_URL = 'https://github.com/085410/LorePier/blob/main/docs/zh-CN/'

export const DOC_PAGES = {
  home: 'capabilities.md',
  tenantAuth: 'operations.md#workspace-access',
  models: 'operations.md#models',
  modelsCompat: 'operations.md#provider-compatibility',
  knowledgeGraph: 'operations.md#knowledge-graph',
  imIntegration: 'operations.md#messaging',
  apiOverview: 'mcp-knowledge.md',
  troubleshootingMigrations: 'operations.md#database-migrations',
  sandboxDeployment: 'operations.md#sandbox',
} as const

export type DocPage = keyof typeof DOC_PAGES

export function docsUrl(page: DocPage): string {
  return DOCS_BASE_URL + DOC_PAGES[page]
}
