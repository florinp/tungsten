import type { AnyComponent } from '@tungsten-admin/core';
import { SelectField } from '@/components/tungsten/fields/select';
import { TextInputField } from '@/components/tungsten/fields/text-input';
import { TextareaField } from '@/components/tungsten/fields/textarea';
import { ToggleField } from '@/components/tungsten/fields/toggle';
import { SchemaForm } from '@/components/tungsten/form';
import { Section } from '@/components/tungsten/layouts/section';
import { DataTable } from '@/components/tungsten/table/table';

/** renderers maps each node type the server sends to the component that draws it. */
export const renderers: Record<string, AnyComponent> = {
  form: SchemaForm,
  table: DataTable,
  'layout.section': Section,
  'field.text-input': TextInputField,
  'field.textarea': TextareaField,
  'field.select': SelectField,
  'field.toggle': ToggleField,
};
