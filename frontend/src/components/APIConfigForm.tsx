import React, { useState } from 'react';
import {
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  TextField,
  Button,
  FormControl,
  InputLabel,
  Select,
  MenuItem,
  Box,
  Typography,
} from '@mui/material';
import { APIConfig, CreateAPIConfigRequest, UpdateAPIConfigRequest } from '../types/api';

interface APIConfigFormProps {
  open: boolean;
  onClose: () => void;
  onSubmit: (config: CreateAPIConfigRequest | UpdateAPIConfigRequest) => void;
  editingConfig?: APIConfig;
  loading?: boolean;
}

const APIConfigForm: React.FC<APIConfigFormProps> = ({
  open,
  onClose,
  onSubmit,
  editingConfig,
  loading = false,
}) => {
  const [formData, setFormData] = useState({
    name: editingConfig?.name || '',
    baseUrl: editingConfig?.baseUrl || '',
    rateType: 'perSec' as 'perSec' | 'perMin',
    rateValue: editingConfig?.ratePerSec || editingConfig?.ratePerMin || 1,
  });

  const [errors, setErrors] = useState<Record<string, string>>({});

  React.useEffect(() => {
    if (editingConfig) {
      setFormData({
        name: editingConfig.name,
        baseUrl: editingConfig.baseUrl,
        rateType: editingConfig.ratePerSec > 0 ? 'perSec' : 'perMin',
        rateValue: editingConfig.ratePerSec || editingConfig.ratePerMin || 1,
      });
    } else {
      setFormData({
        name: '',
        baseUrl: '',
        rateType: 'perSec',
        rateValue: 1,
      });
    }
    setErrors({});
  }, [editingConfig, open]);

  const validateForm = (): boolean => {
    const newErrors: Record<string, string> = {};

    if (!formData.name.trim()) {
      newErrors.name = 'Name is required';
    }

    if (!formData.baseUrl.trim()) {
      newErrors.baseUrl = 'Base URL is required';
    } else {
      try {
        new URL(formData.baseUrl);
      } catch {
        newErrors.baseUrl = 'Invalid URL format';
      }
    }

    if (formData.rateValue <= 0) {
      newErrors.rateValue = 'Rate must be greater than 0';
    }

    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    
    if (!validateForm()) {
      return;
    }

    const config: CreateAPIConfigRequest | UpdateAPIConfigRequest = {
      name: formData.name.trim(),
      baseUrl: formData.baseUrl.trim(),
    };

    if (formData.rateType === 'perSec') {
      config.ratePerSec = formData.rateValue;
    } else {
      config.ratePerMin = formData.rateValue;
    }

    onSubmit(config);
  };

  const handleChange = (field: string) => (e: React.ChangeEvent<HTMLInputElement>) => {
    setFormData(prev => ({
      ...prev,
      [field]: e.target.value,
    }));
    
    // Clear error when user starts typing
    if (errors[field]) {
      setErrors(prev => ({
        ...prev,
        [field]: '',
      }));
    }
  };

  const handleRateTypeChange = (e: any) => {
    setFormData(prev => ({
      ...prev,
      rateType: e.target.value,
    }));
  };

  return (
    <Dialog open={open} onClose={onClose} maxWidth="sm" fullWidth>
      <DialogTitle>
        {editingConfig ? 'Edit API Configuration' : 'Add New API Configuration'}
      </DialogTitle>
      <form onSubmit={handleSubmit}>
        <DialogContent>
          <Box sx={{ display: 'flex', flexDirection: 'column', gap: 2, pt: 1 }}>
            <TextField
              label="API Name"
              value={formData.name}
              onChange={handleChange('name')}
              error={!!errors.name}
              helperText={errors.name}
              fullWidth
              required
            />
            
            <TextField
              label="Base URL"
              value={formData.baseUrl}
              onChange={handleChange('baseUrl')}
              error={!!errors.baseUrl}
              helperText={errors.baseUrl || 'e.g., https://api.example.com'}
              fullWidth
              required
            />
            
            <Box sx={{ display: 'flex', gap: 2, alignItems: 'center' }}>
              <FormControl sx={{ minWidth: 120 }}>
                <InputLabel>Rate Limit</InputLabel>
                <Select
                  value={formData.rateType}
                  onChange={handleRateTypeChange}
                  label="Rate Limit"
                >
                  <MenuItem value="perSec">Per Second</MenuItem>
                  <MenuItem value="perMin">Per Minute</MenuItem>
                </Select>
              </FormControl>
              
              <TextField
                label="Rate Value"
                type="number"
                value={formData.rateValue}
                onChange={handleChange('rateValue')}
                error={!!errors.rateValue}
                helperText={errors.rateValue}
                inputProps={{ min: 0.1, step: 0.1 }}
                sx={{ flexGrow: 1 }}
                required
              />
            </Box>
            
            <Typography variant="body2" color="text.secondary">
              {formData.rateType === 'perSec' 
                ? `Allows ${formData.rateValue} request${formData.rateValue !== 1 ? 's' : ''} per second`
                : `Allows ${formData.rateValue} request${formData.rateValue !== 1 ? 's' : ''} per minute`
              }
            </Typography>
          </Box>
        </DialogContent>
        <DialogActions>
          <Button onClick={onClose} disabled={loading}>
            Cancel
          </Button>
          <Button type="submit" variant="contained" disabled={loading}>
            {loading ? 'Saving...' : (editingConfig ? 'Update' : 'Create')}
          </Button>
        </DialogActions>
      </form>
    </Dialog>
  );
};

export default APIConfigForm;
