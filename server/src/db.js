const { PrismaClient } = require('@prisma/client');

// 单例:避免开发热重载时创建过多数据库连接
const prisma = new PrismaClient();

module.exports = prisma;
