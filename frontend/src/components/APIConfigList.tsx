import React, { useState } from 'react';
import {
  Card,
  CardContent,
  Typography,
  Button,
  Chip,
  Box,
  IconButton,
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  Paper,
  CircularProgress,
} from '@mui/material';
import {
  Edit as EditIcon,
  Delete as DeleteIcon,
  Link as LinkIcon,
  Speed as SpeedIcon,
} from '@mui/icons-material';
import { APIConfig, RateLimitStats } from '../types/api';

interface APIConfigListProps {
  configs: APIConfig[];
  stats: Record<string, RateLimitStats>;
  onEdit: (config: APIConfig) => void;
  onDelete: (id: string) => void;
  loading?: boolean;
  refreshing?: boolean;
}

const APIConfigList: React.FC<APIConfigListProps> = ({
  configs,
  stats,
  onEdit,
  onDelete,
  loading = false,
  refreshing = false,
}) => {
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false);
  const [configToDelete, setConfigToDelete] = useState<APIConfig | null>(null);

  const handleDeleteClick = (config: APIConfig) => {
    setConfigToDelete(config);
    setDeleteDialogOpen(true);
  };

  const handleDeleteConfirm = () => {
    if (configToDelete) {
      onDelete(configToDelete.id);
      setDeleteDialogOpen(false);
      setConfigToDelete(null);
    }
  };

  const handleDeleteCancel = () => {
    setDeleteDialogOpen(false);
    setConfigToDelete(null);
  };

  const formatDate = (dateString: string) => {
    return new Date(dateString).toLocaleString();
  };

  const getRateLimitText = (config: APIConfig) => {
    if (config.ratePerSec > 0) {
      return `${config.ratePerSec}/sec`;
    }
    if (config.ratePerMin > 0) {
      return `${config.ratePerMin}/min`;
    }
    return 'No limit';
  };

  const getStatusColor = (apiId: string) => {
    const stat = stats[apiId];
    if (!stat) return 'default';
    if (stat.isThrottled) return 'warning';
    if (stat.requestsInQueue > 0) return 'info';
    return 'success';
  };

  const getStatusText = (apiId: string) => {
    const stat = stats[apiId];
    if (!stat) return 'Unknown';
    if (stat.isThrottled) return 'Throttled';
    if (stat.requestsInQueue > 0) return `${stat.requestsInQueue} in queue`;
    return 'Ready';
  };

  if (!configs || configs.length === 0) {
    return (
      <Card>
        <CardContent>
          <Typography variant="h6" color="text.secondary" align="center">
            No API configurations found
          </Typography>
          <Typography variant="body2" color="text.secondary" align="center">
            Add your first API configuration to get started
          </Typography>
        </CardContent>
      </Card>
    );
  }

  return (
    <>
      <TableContainer component={Paper}>
        <Table>
          <TableHead>
            <TableRow>
              <TableCell>
                Name
                {refreshing && (
                  <CircularProgress size={16} sx={{ ml: 1 }} />
                )}
              </TableCell>
              <TableCell>Base URL</TableCell>
              <TableCell>Rate Limit</TableCell>
              <TableCell>Status</TableCell>
              <TableCell>Last Request</TableCell>
              <TableCell>Actions</TableCell>
            </TableRow>
          </TableHead>
          <TableBody>
            {(configs || []).map((config) => {
              const stat = stats[config.id];
              return (
                <TableRow key={config.id}>
                  <TableCell>
                    <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
                      <LinkIcon color="primary" />
                      <Typography variant="body1" fontWeight="medium">
                        {config.name}
                      </Typography>
                    </Box>
                  </TableCell>
                  <TableCell>
                    <Typography variant="body2" color="text.secondary">
                      {config.baseUrl}
                    </Typography>
                  </TableCell>
                  <TableCell>
                    <Chip
                      icon={<SpeedIcon />}
                      label={getRateLimitText(config)}
                      size="small"
                      color="primary"
                      variant="outlined"
                    />
                  </TableCell>
                  <TableCell>
                    <Chip
                      label={getStatusText(config.id)}
                      size="small"
                      color={getStatusColor(config.id)}
                    />
                  </TableCell>
                  <TableCell>
                    <Typography variant="body2" color="text.secondary">
                      {stat?.lastRequest ? formatDate(stat.lastRequest) : 'Never'}
                    </Typography>
                  </TableCell>
                  <TableCell>
                    <Box sx={{ display: 'flex', gap: 1 }}>
                      <IconButton
                        size="small"
                        onClick={() => onEdit(config)}
                        disabled={loading}
                      >
                        <EditIcon />
                      </IconButton>
                      <IconButton
                        size="small"
                        onClick={() => handleDeleteClick(config)}
                        disabled={loading}
                        color="error"
                      >
                        <DeleteIcon />
                      </IconButton>
                    </Box>
                  </TableCell>
                </TableRow>
              );
            })}
          </TableBody>
        </Table>
      </TableContainer>

      <Dialog open={deleteDialogOpen} onClose={handleDeleteCancel}>
        <DialogTitle>Delete API Configuration</DialogTitle>
        <DialogContent>
          <Typography>
            Are you sure you want to delete the API configuration for{' '}
            <strong>{configToDelete?.name}</strong>?
          </Typography>
          <Typography variant="body2" color="text.secondary" sx={{ mt: 1 }}>
            This action cannot be undone and will stop all rate limiting for this API.
          </Typography>
        </DialogContent>
        <DialogActions>
          <Button onClick={handleDeleteCancel}>Cancel</Button>
          <Button onClick={handleDeleteConfirm} color="error" variant="contained">
            Delete
          </Button>
        </DialogActions>
      </Dialog>
    </>
  );
};

export default APIConfigList;
