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
          minHeight: 38,
          boxShadow: 'none',
          fontSize: '0.82rem',
          transition: 'background-color 0.2s ease, border-color 0.2s ease, box-shadow 0.2s ease, transform 0.2s ease',
          '&:hover': {
            boxShadow: 'none',
          },
        },
        contained: {
          background: 'linear-gradient(180deg, #5F49FF 0%, #533AFD 100%)',
          color: '#FFFFFF',
          boxShadow: '0 8px 20px -14px rgba(83, 58, 253, 0.9)',
          '&:hover': {
            background: 'linear-gradient(180deg, #5540EE 0%, #4032C8 100%)',
            boxShadow: '0 10px 24px -14px rgba(83, 58, 253, 0.95)',
          },
        },
        outlined: {
          borderColor: '#CFDAE8',
          color: '#061B31',
          backgroundColor: 'rgba(255,255,255,0.72)',
          '&:hover': {
            borderColor: '#AEBECD',
            backgroundColor: '#FFFFFF',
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
          borderTop: '1px solid #DCE7F2',
          borderBottom: '1px solid #E6EDF5',
          borderRadius: 0,
          boxShadow: 'none',
          backgroundColor: 'transparent',
        },
      },
    },
    MuiTableCell: {
      styleOverrides: {
        head: {
          fontFamily: sans,
          fontSize: '0.67rem',
          fontWeight: 700,
          textTransform: 'uppercase',
          letterSpacing: '0.16em',
          color: '#6A7B91',
          backgroundColor: 'rgba(246, 249, 252, 0.72)',
          borderBottom: '1px solid #DCE7F2',
          whiteSpace: 'nowrap',
        },
        body: {
          borderBottomColor: '#EAF0F6',
          fontSize: '0.855rem',
          color: '#334155',
          fontVariantNumeric: 'tabular-nums',
        },
      },
    },
    MuiTableRow: {
      styleOverrides: {
        root: {
          transition: 'background-color 0.18s ease',
          '&:hover': {
            backgroundColor: '#F7FAFD',
          },
        },
      },
    },
    MuiDialog: {
      styleOverrides: {
        paper: {
          borderRadius: 14,
          border: '1px solid #E3EBF4',
          boxShadow: '0 32px 80px -44px rgba(6, 27, 49, 0.45)',
        },
      },
    },
    MuiOutlinedInput: {
      styleOverrides: {
        root: {
          borderRadius: 8,
          backgroundColor: '#FFFFFF',
          '& fieldset': {
            borderColor: '#CFDAE8',
            transition: 'border-color 0.2s ease, box-shadow 0.2s ease',
          },
          '&:hover fieldset': {
            borderColor: '#AEBECD',
          },
          '&.Mui-focused fieldset': {
            borderWidth: 1,
            borderColor: '#533AFD',
          },
          '&.Mui-focused': {
            boxShadow: '0 0 0 3px rgba(83, 58, 253, 0.08)',
          },
        },
      },
    },
    MuiAlert: {
      styleOverrides: {
        root: {
          borderRadius: 8,
          fontSize: '0.82rem',
          alignItems: 'center',
        },
        standard: {
          border: '1px solid transparent',
        },
      },
    },
    MuiTooltip: {
      styleOverrides: {
        tooltip: {
          fontFamily: mono,
          backgroundColor: '#061B31',
          borderRadius: 6,
          fontSize: '0.7rem',
          padding: '6px 9px',
          boxShadow: '0 10px 24px -16px rgba(6, 27, 49, 0.7)',
        },
      },
    },
  },
});
