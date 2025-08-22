import express from 'express';
import cors from 'cors';
import helmet from 'helmet';
import dotenv from 'dotenv';
import { createLogger } from '../../shared/utils';
import { registerService, deregisterService } from './services/consulService';
import { connectDatabase } from './database/connection';
import { connectRedis } from './services/redisService';

// Load environment variables
dotenv.config();

// Create Express app
const app = express();
const port = process.env.USER_SERVICE_PORT || 3001;

// Create logger
const logger = createLogger(parseInt(process.env.LOG_LEVEL || '2'));

// Middleware
app.use(helmet());
app.use(cors({
  origin: process.env.CORS_ORIGIN || 'http://localhost:3000',
  credentials: true
}));
app.use(express.json({ limit: '10mb' }));
app.use(express.urlencoded({ extended: true, limit: '10mb' }));

// Health check endpoint
app.get('/health', (req, res) => {
  res.status(200).json({
    status: 'healthy',
    service: 'user-service',
    timestamp: new Date().toISOString(),
    uptime: process.uptime(),
    database: 'connected', // You can add actual DB health check here
    redis: 'connected' // You can add actual Redis health check here
  });
});

// Import and use route handlers
import { authRoutes } from './routes/authRoutes';
import { userRoutes } from './routes/userRoutes';
import { profileRoutes } from './routes/profileRoutes';

// API Routes
app.use('/api/users', authRoutes);
app.use('/api/users', userRoutes);
app.use('/api/users', profileRoutes);

// Error handling middleware
app.use((err: any, req: express.Request, res: express.Response, next: express.NextFunction) => {
  logger.error('Unhandled error:', err);
  
  res.status(err.status || 500).json({
    success: false,
    error: err.message || 'Internal Server Error',
    timestamp: new Date().toISOString()
  });
});

// 404 handler
app.use('*', (req, res) => {
  res.status(404).json({
    success: false,
    error: 'Route not found',
    timestamp: new Date().toISOString()
  });
});

// Initialize services and start server
async function startServer() {
  try {
    // Connect to database
    await connectDatabase();
    logger.info('Database connected successfully');

    // Connect to Redis
    await connectRedis();
    logger.info('Redis connected successfully');

    // Register service with Consul
    await registerService();
    logger.info('Service registered with Consul');

    // Start server
    app.listen(port, () => {
      logger.info(`User Service started on port ${port}`);
      logger.info(`Health check: http://localhost:${port}/health`);
    });

  } catch (error) {
    logger.error('Failed to start server:', error);
    process.exit(1);
  }
}

// Graceful shutdown
process.on('SIGTERM', async () => {
  logger.info('SIGTERM received, shutting down gracefully');
  
  try {
    await deregisterService();
    logger.info('Service deregistered from Consul');
    process.exit(0);
  } catch (error) {
    logger.error('Error during shutdown:', error);
    process.exit(1);
  }
});

process.on('SIGINT', async () => {
  logger.info('SIGINT received, shutting down gracefully');
  
  try {
    await deregisterService();
    logger.info('Service deregistered from Consul');
    process.exit(0);
  } catch (error) {
    logger.error('Error during shutdown:', error);
    process.exit(1);
  }
});

// Start the server
startServer();

export default app;
