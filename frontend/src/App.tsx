import React, { useState, useEffect, useCallback } from 'react';
import {
  ThemeProvider,
  createTheme,
  CssBaseline,
  Container,
  AppBar,
  Toolbar,
  Typography,
  Box,
  Tabs,
  Tab,
  Fab,
  Snackbar,
  Alert,
  CircularProgress,
  Button,
} from '@mui/material';
import {
  Add as AddIcon,
  Settings as SettingsIcon,
  BarChart as BarChartIcon,
  Refresh as RefreshIcon,
} from '@mui/icons-material';
import APIConfigList from './components/APIConfigList';
import APIConfigForm from './components/APIConfigForm';
import StatsChart from './components/StatsChart';
import { apiService } from './services/api';
import { APIConfig, CreateAPIConfigRequest, UpdateAPIConfigRequest, RateLimitStats } from './types/api';

const theme = createTheme({
  palette: {
    mode: 'light',
    primary: {
      main: '#1976d2',
    },
    secondary: {
      main: '#dc004e',
    },
  },
});

interface TabPanelProps {
  children?: React.ReactNode;
  index: number;
  value: number;
}

function TabPanel(props: TabPanelProps) {
  const { children, value, index, ...other } = props;

  return (
    <div
      role="tabpanel"
      hidden={value !== index}
      id={`simple-tabpanel-${index}`}
      aria-labelledby={`simple-tab-${index}`}
      {...other}
    >
      {value === index && (
        <Box sx={{ p: 3 }}>
          {children}
        </Box>
      )}
    </div>
  );
}

function App() {
  const [tabValue, setTabValue] = useState(0);
  const [configs, setConfigs] = useState<APIConfig[]>([]);
  const [stats, setStats] = useState<Record<string, RateLimitStats>>({});
  const [loading, setLoading] = useState(true);
  const [refreshing, setRefreshing] = useState(false);
  const [formOpen, setFormOpen] = useState(false);
  const [editingConfig, setEditingConfig] = useState<APIConfig | undefined>();
  const [snackbar, setSnackbar] = useState<{
    open: boolean;
    message: string;
    severity: 'success' | 'error' | 'warning' | 'info';
  }>({
    open: false,
    message: '',
    severity: 'info',
  });

  const showSnackbar = (message: string, severity: 'success' | 'error' | 'warning' | 'info' = 'info') => {
    setSnackbar({ open: true, message, severity });
  };

  const loadData = useCallback(async (isInitialLoad = false) => {
    try {
      if (isInitialLoad) {
        setLoading(true);
      } else {
        setRefreshing(true);
      }
      
      const [configsData, statsData] = await Promise.all([
        apiService.getAPIConfigs(),
        apiService.getStats(),
      ]);
      setConfigs(configsData);
      setStats(statsData as Record<string, RateLimitStats>);
    } catch (error) {
      console.error('Failed to load data:', error);
      showSnackbar('Failed to load data', 'error');
    } finally {
      if (isInitialLoad) {
        setLoading(false);
      } else {
        setRefreshing(false);
      }
    }
  }, []);

  useEffect(() => {
    loadData(true); // Initial load
    
    // Refresh data every 15 seconds (further reduced to minimize flickering)
    const interval = setInterval(() => loadData(false), 15000);
    return () => clearInterval(interval);
  }, [loadData]);

  const handleTabChange = (event: React.SyntheticEvent, newValue: number) => {
    setTabValue(newValue);
  };

  const handleAddConfig = () => {
    setEditingConfig(undefined);
    setFormOpen(true);
  };

  const handleEditConfig = (config: APIConfig) => {
    setEditingConfig(config);
    setFormOpen(true);
  };

  const handleFormClose = () => {
    setFormOpen(false);
    setEditingConfig(undefined);
  };

  const handleFormSubmit = async (configData: CreateAPIConfigRequest | UpdateAPIConfigRequest) => {
    try {
      setLoading(true);
      
      if (editingConfig) {
        await apiService.updateAPIConfig(editingConfig.id, configData as UpdateAPIConfigRequest);
        showSnackbar('API configuration updated successfully', 'success');
      } else {
        await apiService.createAPIConfig(configData as CreateAPIConfigRequest);
        showSnackbar('API configuration created successfully', 'success');
      }
      
      setFormOpen(false);
      setEditingConfig(undefined);
      await loadData();
    } catch (error) {
      console.error('Failed to save configuration:', error);
      showSnackbar('Failed to save configuration', 'error');
    } finally {
      setLoading(false);
    }
  };

  const handleDeleteConfig = async (id: string) => {
    try {
      setLoading(true);
      await apiService.deleteAPIConfig(id);
      showSnackbar('API configuration deleted successfully', 'success');
      await loadData();
    } catch (error) {
      console.error('Failed to delete configuration:', error);
      showSnackbar('Failed to delete configuration', 'error');
    } finally {
      setLoading(false);
    }
  };

  const handleSnackbarClose = () => {
    setSnackbar(prev => ({ ...prev, open: false }));
  };

  if (loading && configs.length === 0) {
    return (
      <ThemeProvider theme={theme}>
        <CssBaseline />
        <Box
          sx={{
            display: 'flex',
            justifyContent: 'center',
            alignItems: 'center',
            height: '100vh',
          }}
        >
          <CircularProgress />
        </Box>
      </ThemeProvider>
    );
  }

  return (
    <ThemeProvider theme={theme}>
      <CssBaseline />
      <AppBar position="static">
        <Toolbar>
          <Typography variant="h6" component="div" sx={{ flexGrow: 1 }}>
            Balrog Gate - API Rate Limit Proxy
          </Typography>
        </Toolbar>
      </AppBar>

      <Container maxWidth="xl" sx={{ mt: 4, mb: 4 }}>
        <Box sx={{ borderBottom: 1, borderColor: 'divider', display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <Tabs value={tabValue} onChange={handleTabChange}>
            <Tab icon={<SettingsIcon />} label="API Configurations" />
            <Tab icon={<BarChartIcon />} label="Statistics" />
          </Tabs>
          <Button
            startIcon={<RefreshIcon />}
            onClick={() => loadData(false)}
            disabled={refreshing}
            size="small"
            sx={{ mr: 2 }}
          >
            {refreshing ? 'Refreshing...' : 'Refresh'}
          </Button>
        </Box>

        <TabPanel value={tabValue} index={0}>
          <APIConfigList
            configs={configs}
            stats={stats}
            onEdit={handleEditConfig}
            onDelete={handleDeleteConfig}
            loading={loading}
            refreshing={refreshing}
          />
        </TabPanel>

        <TabPanel value={tabValue} index={1}>
          <StatsChart stats={stats} refreshing={refreshing} />
        </TabPanel>

        <Fab
          color="primary"
          aria-label="add"
          sx={{
            position: 'fixed',
            bottom: 16,
            right: 16,
          }}
          onClick={handleAddConfig}
        >
          <AddIcon />
        </Fab>

        <APIConfigForm
          open={formOpen}
          onClose={handleFormClose}
          onSubmit={handleFormSubmit}
          editingConfig={editingConfig}
          loading={loading}
        />

        <Snackbar
          open={snackbar.open}
          autoHideDuration={6000}
          onClose={handleSnackbarClose}
        >
          <Alert onClose={handleSnackbarClose} severity={snackbar.severity}>
            {snackbar.message}
          </Alert>
        </Snackbar>
      </Container>
    </ThemeProvider>
  );
}

export default App;
