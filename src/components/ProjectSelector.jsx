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
    <Select value={selectedProjectId != null ? String(selectedProjectId) : ''} onValueChange={(value) => onSelectProject(projects.find((project) => String(project.id) === value)?.id ?? null)}>
      <SelectTrigger className="w-full min-w-0" aria-label="切换项目">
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
