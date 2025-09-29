import React from 'react';
import {
  Card,
  CardContent,
  Typography,
  Box,
  Grid,
  Chip,
  LinearProgress,
  CircularProgress,
} from '@mui/material';
import {
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
  BarChart,
  Bar,
} from 'recharts';
import { RateLimitStats } from '../types/api';

interface StatsChartProps {
  stats: Record<string, RateLimitStats>;
  refreshing?: boolean;
}

const StatsChart: React.FC<StatsChartProps> = ({ stats, refreshing = false }) => {
  const statsArray = Object.values(stats || {});
  
  // Prepare data for charts
  const chartData = statsArray.map((stat, index) => ({
    name: `API ${index + 1}`,
    currentRate: Math.round(stat.currentRate * 100) / 100,
    requestsInQueue: stat.requestsInQueue,
    averageInterval: Math.round(stat.averageInterval),
  }));

  const totalRequestsInQueue = statsArray.reduce((sum, stat) => sum + stat.requestsInQueue, 0);
  const throttledAPIs = statsArray.filter(stat => stat.isThrottled).length;
  const totalAPIs = statsArray.length;

  return (
    <Box sx={{ display: 'flex', flexDirection: 'column', gap: 3 }}>
      {/* Summary Cards */}
      <Grid container spacing={2}>
        <Grid item xs={12} sm={6} md={3}>
          <Card>
            <CardContent>
              <Typography color="textSecondary" gutterBottom>
                Total APIs
                {refreshing && (
                  <CircularProgress size={16} sx={{ ml: 1 }} />
                )}
              </Typography>
              <Typography variant="h4">
                {totalAPIs}
              </Typography>
            </CardContent>
          </Card>
        </Grid>
        <Grid item xs={12} sm={6} md={3}>
          <Card>
            <CardContent>
              <Typography color="textSecondary" gutterBottom>
                Requests in Queue
              </Typography>
              <Typography variant="h4" color={totalRequestsInQueue > 0 ? 'warning.main' : 'success.main'}>
                {totalRequestsInQueue}
              </Typography>
            </CardContent>
          </Card>
        </Grid>
        <Grid item xs={12} sm={6} md={3}>
          <Card>
            <CardContent>
              <Typography color="textSecondary" gutterBottom>
                Throttled APIs
              </Typography>
              <Typography variant="h4" color={throttledAPIs > 0 ? 'error.main' : 'success.main'}>
                {throttledAPIs}
              </Typography>
            </CardContent>
          </Card>
        </Grid>
        <Grid item xs={12} sm={6} md={3}>
          <Card>
            <CardContent>
              <Typography color="textSecondary" gutterBottom>
                Health Status
              </Typography>
              <Chip
                label={throttledAPIs === 0 ? 'Healthy' : 'Degraded'}
                color={throttledAPIs === 0 ? 'success' : 'warning'}
                size="small"
              />
            </CardContent>
          </Card>
        </Grid>
      </Grid>

      {/* Charts */}
      <Grid container spacing={3}>
        <Grid item xs={12} md={6}>
          <Card>
            <CardContent>
              <Typography variant="h6" gutterBottom>
                Current Rate by API
              </Typography>
              <Box sx={{ height: 300 }}>
                <ResponsiveContainer width="100%" height="100%">
                  <BarChart data={chartData}>
                    <CartesianGrid strokeDasharray="3 3" />
                    <XAxis dataKey="name" />
                    <YAxis />
                    <Tooltip />
                    <Bar dataKey="currentRate" fill="#8884d8" />
                  </BarChart>
                </ResponsiveContainer>
              </Box>
            </CardContent>
          </Card>
        </Grid>
        
        <Grid item xs={12} md={6}>
          <Card>
            <CardContent>
              <Typography variant="h6" gutterBottom>
                Queue Status
              </Typography>
              <Box sx={{ height: 300 }}>
                <ResponsiveContainer width="100%" height="100%">
                  <BarChart data={chartData}>
                    <CartesianGrid strokeDasharray="3 3" />
                    <XAxis dataKey="name" />
                    <YAxis />
                    <Tooltip />
                    <Bar dataKey="requestsInQueue" fill="#82ca9d" />
                  </BarChart>
                </ResponsiveContainer>
              </Box>
            </CardContent>
          </Card>
        </Grid>
      </Grid>

      {/* Detailed Stats */}
      <Card>
        <CardContent>
          <Typography variant="h6" gutterBottom>
            API Performance Details
          </Typography>
          <Box sx={{ display: 'flex', flexDirection: 'column', gap: 2 }}>
            {statsArray.map((stat, index) => (
              <Box key={stat.apiId} sx={{ p: 2, border: 1, borderColor: 'divider', borderRadius: 1 }}>
                <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', mb: 1 }}>
                  <Typography variant="subtitle1" fontWeight="medium">
                    API {index + 1}
                  </Typography>
                  <Chip
                    label={stat.isThrottled ? 'Throttled' : 'Active'}
                    color={stat.isThrottled ? 'warning' : 'success'}
                    size="small"
                  />
                </Box>
                
                <Grid container spacing={2}>
                  <Grid item xs={6} sm={3}>
                    <Typography variant="body2" color="text.secondary">
                      Current Rate
                    </Typography>
                    <Typography variant="body1">
                      {stat.currentRate.toFixed(2)} req/s
                    </Typography>
                  </Grid>
                  <Grid item xs={6} sm={3}>
                    <Typography variant="body2" color="text.secondary">
                      Queue Length
                    </Typography>
                    <Typography variant="body1">
                      {stat.requestsInQueue}
                    </Typography>
                  </Grid>
                  <Grid item xs={6} sm={3}>
                    <Typography variant="body2" color="text.secondary">
                      Avg Interval
                    </Typography>
                    <Typography variant="body1">
                      {stat.averageInterval.toFixed(0)}ms
                    </Typography>
                  </Grid>
                  <Grid item xs={6} sm={3}>
                    <Typography variant="body2" color="text.secondary">
                      Last Request
                    </Typography>
                    <Typography variant="body1">
                      {stat.lastRequest ? new Date(stat.lastRequest).toLocaleTimeString() : 'Never'}
                    </Typography>
                  </Grid>
                </Grid>
                
                {stat.requestsInQueue > 0 && (
                  <Box sx={{ mt: 1 }}>
                    <Typography variant="body2" color="text.secondary" gutterBottom>
                      Queue Progress
                    </Typography>
                    <LinearProgress 
                      variant="determinate" 
                      value={Math.min((stat.requestsInQueue / 10) * 100, 100)} 
                      color="warning"
                    />
                  </Box>
                )}
              </Box>
            ))}
          </Box>
        </CardContent>
      </Card>
    </Box>
  );
};

export default StatsChart;
