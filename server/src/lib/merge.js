// 同步核心:按 id 做 upsert + 后写者赢(updatedAt 新的胜)。
// 带所有权保护:一次推送只能动属于当前登录用户的项目及其子实体。
const prisma = require('../db');

function toDate(v) {
  const d = v ? new Date(v) : new Date();
  return isNaN(d.getTime()) ? new Date() : d;
}

function pickProject(p, userId) {
  return {
    id: String(p.id),
    userId,
    name: p.name != null ? String(p.name) : '未命名项目',
    updatedAt: toDate(p.updatedAt),
    createdAt: p.createdAt ? toDate(p.createdAt) : new Date(),
  };
}

function pickCategory(c) {
  return {
    id: String(c.id),
    projectId: String(c.projectId),
    parentId: c.parentId != null ? String(c.parentId) : null,
    name: c.name != null ? String(c.name) : '未命名分类',
    updatedAt: toDate(c.updatedAt),
  };
}

function pickEquipment(e) {
  return {
    id: String(e.id),
    projectId: String(e.projectId),
    categoryId: e.categoryId != null ? String(e.categoryId) : null,
    name: e.name != null ? String(e.name) : '未命名装备',
    weight: e.weight != null ? Number(e.weight) : null,
    price: e.price != null ? Number(e.price) : null,
    notes: e.notes != null ? String(e.notes) : null,
    updatedAt: toDate(e.updatedAt),
  };
}

function pickLibraryItem(l, userId) {
  return {
    id: String(l.id),
    userId,
    name: l.name != null ? String(l.name) : '未命名装备',
    weight: l.weight != null ? Number(l.weight) : null,
    price: l.price != null ? Number(l.price) : null,
    notes: l.notes != null ? String(l.notes) : null,
    updatedAt: toDate(l.updatedAt),
  };
}

// 推送:整份数据按 id upsert,后写者赢
async function pushData(userId, incoming) {
  const projects = Array.isArray(incoming.projects) ? incoming.projects : [];
  const categories = Array.isArray(incoming.categories) ? incoming.categories : [];
  const equipment = Array.isArray(incoming.equipment) ? incoming.equipment : [];
  const library = Array.isArray(incoming.library) ? incoming.library : [];

  // 1) 项目(带所有权保护)
  for (const p of projects) {
    const row = pickProject(p, userId);
    const existing = await prisma.project.findUnique({ where: { id: row.id } });
    if (existing) {
      if (existing.userId !== userId) continue; // 不是你的项目,拒绝改动
      if (row.updatedAt >= existing.updatedAt) {
        await prisma.project.update({
          where: { id: row.id },
          data: { name: row.name, updatedAt: row.updatedAt },
        });
      }
    } else {
      await prisma.project.create({ data: row });
    }
  }

  // 2) 确认本次推送中、确实属于本用户的项目 id 集合
  const pushedIds = [...new Set(projects.map((p) => String(p.id)))];
  const owned = await prisma.project.findMany({
    where: { id: { in: pushedIds }, userId },
    select: { id: true },
  });
  const ownedIds = new Set(owned.map((p) => p.id));

  // 3) 分类(只能挂到自己的项目)
  for (const c of categories) {
    const row = pickCategory(c);
    if (!ownedIds.has(row.projectId)) continue;
    const existing = await prisma.category.findUnique({ where: { id: row.id } });
    if (existing) {
      if (!ownedIds.has(existing.projectId)) continue;
      if (row.updatedAt >= existing.updatedAt) {
        await prisma.category.update({
          where: { id: row.id },
          data: { projectId: row.projectId, parentId: row.parentId, name: row.name, updatedAt: row.updatedAt },
        });
      }
    } else {
      await prisma.category.create({ data: row });
    }
  }

  // 4) 装备(只能挂到自己的项目)
  for (const e of equipment) {
    const row = pickEquipment(e);
    if (!ownedIds.has(row.projectId)) continue;
    const existing = await prisma.equipment.findUnique({ where: { id: row.id } });
    if (existing) {
      if (!ownedIds.has(existing.projectId)) continue;
      if (row.updatedAt >= existing.updatedAt) {
        await prisma.equipment.update({
          where: { id: row.id },
          data: {
            projectId: row.projectId,
            categoryId: row.categoryId,
            name: row.name,
            weight: row.weight,
            price: row.price,
            notes: row.notes,
            updatedAt: row.updatedAt,
          },
        });
      }
    } else {
      await prisma.equipment.create({ data: row });
    }
  }

  // 5) 常用装备收藏库(用户级,按 userId 归属 + 后写者赢)
  for (const l of library) {
    const row = pickLibraryItem(l, userId);
    const existing = await prisma.libraryItem.findUnique({ where: { id: row.id } });
    if (existing) {
      if (existing.userId !== userId) continue;
      if (row.updatedAt >= existing.updatedAt) {
        await prisma.libraryItem.update({
          where: { id: row.id },
          data: {
            name: row.name,
            weight: row.weight,
            price: row.price,
            notes: row.notes,
            updatedAt: row.updatedAt,
          },
        });
      }
    } else {
      await prisma.libraryItem.create({ data: row });
    }
  }
}

// 拉取:返回当前用户全部未删除数据
async function pullData(userId) {
  const projects = await prisma.project.findMany({ where: { userId, deletedAt: null } });
  const projectIds = projects.map((p) => p.id);
  const categories = await prisma.category.findMany({
    where: { projectId: { in: projectIds }, deletedAt: null },
  });
  const equipment = await prisma.equipment.findMany({
    where: { projectId: { in: projectIds }, deletedAt: null },
  });
  const library = await prisma.libraryItem.findMany({ where: { userId, deletedAt: null } });
  return { projects, categories, equipment, library };
}

// 软删除:把指定 id 置 deletedAt(墓碑),带所有权校验。
// projects 按 userId 校验;categories/equipment 按其所属项目是否归本用户校验。
// 级联由前端计算好 id 一并传入(分类子树 + 其下装备),这里只负责按 id 打墓碑。
function uniqStr(arr) {
  return [...new Set((Array.isArray(arr) ? arr : []).map((x) => String(x)))];
}

async function softDelete(userId, payload) {
  const now = new Date();
  const projectIds = uniqStr(payload && payload.projects);
  const categoryIds = uniqStr(payload && payload.categories);
  const equipmentIds = uniqStr(payload && payload.equipment);
  const libraryIds = uniqStr(payload && payload.library);

  // 本用户拥有的项目 id(用于校验 category/equipment 归属)
  const owned = await prisma.project.findMany({ where: { userId }, select: { id: true } });
  const ownedIds = owned.map((p) => p.id);

  if (projectIds.length) {
    await prisma.project.updateMany({
      where: { id: { in: projectIds }, userId },
      data: { deletedAt: now },
    });
  }
  if (categoryIds.length && ownedIds.length) {
    await prisma.category.updateMany({
      where: { id: { in: categoryIds }, projectId: { in: ownedIds } },
      data: { deletedAt: now },
    });
  }
  if (equipmentIds.length && ownedIds.length) {
    await prisma.equipment.updateMany({
      where: { id: { in: equipmentIds }, projectId: { in: ownedIds } },
      data: { deletedAt: now },
    });
  }
  if (libraryIds.length) {
    await prisma.libraryItem.updateMany({
      where: { id: { in: libraryIds }, userId },
      data: { deletedAt: now },
    });
  }
}

module.exports = { pushData, pullData, softDelete };
