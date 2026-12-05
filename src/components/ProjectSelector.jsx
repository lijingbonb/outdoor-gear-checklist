import React from 'react';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from './Select';

export default function ProjectSelector({ projects, selectedProjectId, onSelectProject }) {
  return (
    <Select value={selectedProjectId ? String(selectedProjectId) : ''} onValueChange={(value) => onSelectProject(value ? Number(value) : null)}>
      <SelectTrigger className="w-full">
        <SelectValue placeholder="选择项目..." />
      </SelectTrigger>
      <SelectContent>
        {projects.map((project) => (
          <SelectItem key={project.id} value={String(project.id)}>
            {project.name}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  );
}
