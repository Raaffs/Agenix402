import { createTheme } from '@mui/material/styles';

const sans =
  '"Inter Tight", system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif';
const mono = '"JetBrains Mono", ui-monospace, SFMono-Regular, Menlo, monospace';

export const lightTheme = createTheme({
  palette: {
    mode: 'light',
    primary: {
      main: '#533AFD',
      light: '#F0EFFF',
      dark: '#4032C8',
      contrastText: '#FFFFFF',
    },
    secondary: {
      main: '#061B31',
      light: '#F6F9FC',
      dark: '#0D1738',
    },
    background: {
      default: '#FBFCFE',
      paper: '#FFFFFF',
    },
    text: {
      primary: '#061B31',
      secondary: '#50617A',
    },
    divider: '#E5EDF5',
    success: {
      main: '#00A86B',
      light: '#ECFDF5',
      dark: '#047857',
    },
    error: {
      main: '#D92D5A',
    },
    warning: {
      main: '#D97706',
    },
  },
  typography: {
    fontFamily: sans,
    h4: {
      fontWeight: 400,
      letterSpacing: '-0.05em',
      lineHeight: 1.05,
    },
    h5: {
      fontWeight: 400,
      letterSpacing: '-0.04em',
      lineHeight: 1.1,
    },
    h6: {
      fontWeight: 500,
      letterSpacing: '-0.03em',
    },
    subtitle1: {
      fontWeight: 500,
      letterSpacing: '-0.02em',
    },
    body2: {
      fontSize: '0.875rem',
      lineHeight: 1.6,
    },
    caption: {
      letterSpacing: '0.04em',
    },
    button: {
      textTransform: 'none',
      fontWeight: 500,
      letterSpacing: '-0.01em',
    },
  },
  shape: {
    borderRadius: 4,
  },
  components: {
    MuiButton: {
      styleOverrides: {
        root: {
          borderRadius: 999,
          paddingInline: 18,
          paddingBlock: 8,
          minHeight: 36,
          boxShadow: 'none',
          fontSize: '0.82rem',
          '&:hover': {
            boxShadow: 'none',
          },
        },
        contained: {
          background: '#533AFD',
          color: '#FFFFFF',
          '&:hover': {
            background: '#4032C8',
          },
        },
        outlined: {
          borderColor: '#D4DEE9',
          color: '#061B31',
          '&:hover': {
            borderColor: '#061B31',
            backgroundColor: '#F8FAFD',
          },
        },
      },
    },
    MuiPaper: {
      styleOverrides: {
        root: {
          backgroundImage: 'none',
        },
      },
    },
    MuiTableContainer: {
      styleOverrides: {
        root: {
          borderTop: '1px solid #D4DEE9',
          borderBottom: '1px solid #E5EDF5',
          borderRadius: 0,
          boxShadow: 'none',
        },
      },
    },
    MuiTableCell: {
      styleOverrides: {
        head: {
          fontFamily: sans,
          fontSize: '0.68rem',
          fontWeight: 600,
          textTransform: 'uppercase',
          letterSpacing: '0.16em',
          color: '#64748D',
          backgroundColor: 'transparent',
          borderBottom: '1px solid #D4DEE9',
          whiteSpace: 'nowrap',
        },
        body: {
          borderBottomColor: '#EDF2F7',
          fontSize: '0.855rem',
          color: '#334155',
          fontVariantNumeric: 'tabular-nums',
        },
      },
    },
    MuiTableRow: {
      styleOverrides: {
        root: {
          '&:hover': {
            backgroundColor: '#F8FAFD',
          },
        },
      },
    },
    MuiDialog: {
      styleOverrides: {
        paper: {
          borderRadius: 8,
          border: '1px solid #E5EDF5',
          boxShadow: '0 32px 80px -44px rgba(6, 27, 49, 0.45)',
        },
      },
    },
    MuiOutlinedInput: {
      styleOverrides: {
        root: {
          borderRadius: 4,
          backgroundColor: '#FFFFFF',
          '& fieldset': {
            borderColor: '#D4DEE9',
          },
          '&:hover fieldset': {
            borderColor: '#AFC0D2',
          },
          '&.Mui-focused fieldset': {
            borderWidth: 1,
            borderColor: '#533AFD',
          },
        },
      },
    },
    MuiAlert: {
      styleOverrides: {
        root: {
          borderRadius: 2,
          fontSize: '0.82rem',
        },
      },
    },
    MuiTooltip: {
      styleOverrides: {
        tooltip: {
          fontFamily: mono,
          backgroundColor: '#061B31',
          borderRadius: 2,
          fontSize: '0.7rem',
          padding: '6px 9px',
        },
      },
    },
  },
});
