import { Box } from '@mui/material'
import ReactMarkdown from 'react-markdown'

const safeUrlTransform = (url: string): string => {
  const trimmed = url.trim()
  if (!trimmed || trimmed.startsWith('//')) return ''
  try {
    const parsed = new URL(trimmed, 'https://placeholder.local')
    if (
      parsed.protocol === 'http:' ||
      parsed.protocol === 'https:' ||
      parsed.protocol === 'mailto:'
    ) {
      return trimmed
    }
  } catch {
    return ''
  }
  return ''
}

export function SafeMarkdown({ content }: { content: string }) {
  return (
    <Box
      sx={{
        lineHeight: 1.65,
        '& h1, & h2, & h3, & h4': { mt: 2, mb: 1, fontWeight: 700 },
        '& p': { mt: 0, mb: 1.25 },
        '& ul, & ol': { pl: 3, mb: 1.25 },
        '& blockquote': {
          borderLeft: '3px solid',
          borderColor: 'divider',
          pl: 2,
          ml: 0,
          color: 'text.secondary',
        },
        '& code': {
          bgcolor: 'action.hover',
          px: 0.5,
          py: 0.25,
          borderRadius: 0.5,
          fontFamily: 'monospace',
          fontSize: '0.875em',
        },
        '& pre': {
          bgcolor: 'action.hover',
          p: 1.5,
          borderRadius: 1,
          overflowX: 'auto',
        },
        '& a': {
          color: 'primary.main',
          textDecoration: 'underline',
        },
      }}
    >
      <ReactMarkdown
        urlTransform={safeUrlTransform}
        components={{
          a: ({ href, children }) => (
            <a href={href} target="_blank" rel="noopener noreferrer">
              {children}
            </a>
          ),
        }}
      >
        {content}
      </ReactMarkdown>
    </Box>
  )
}
