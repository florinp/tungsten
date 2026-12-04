import type { AnyComponent } from '@tungsten-admin/core';
import { ActionsLayout } from '@/components/tungsten/actions/actions-layout';
import { ErrorPage } from '@/components/tungsten/error';
import { CheckboxField } from '@/components/tungsten/fields/checkbox';
import { CheckboxListField } from '@/components/tungsten/fields/checkbox-list';
import { ColorPickerField } from '@/components/tungsten/fields/color-picker';
import { DateTimePickerField } from '@/components/tungsten/fields/date-time-picker';
import { FileUploadField } from '@/components/tungsten/fields/file-upload';
import { HiddenField } from '@/components/tungsten/fields/hidden';
import { OneTimeCodeField } from '@/components/tungsten/fields/one-time-code';
import { KeyValueField } from '@/components/tungsten/fields/key-value';
import { RadioField } from '@/components/tungsten/fields/radio';
import { RepeaterField } from '@/components/tungsten/fields/repeater';
import { SelectField } from '@/components/tungsten/fields/select';
import { TagsInputField } from '@/components/tungsten/fields/tags-input';
import { TextEntry } from '@/components/tungsten/fields/text';
import { TextInputField } from '@/components/tungsten/fields/text-input';
import { TextareaField } from '@/components/tungsten/fields/textarea';
import { ToggleField } from '@/components/tungsten/fields/toggle';
import { ToggleButtonsField } from '@/components/tungsten/fields/toggle-buttons';
import { ColorEntry, IconEntry, ImageEntry, Infolist, KeyValueEntry, RepeatableEntry, TextEntry as TextEntryNode } from '@/components/tungsten/entries/entries';
import { SchemaForm } from '@/components/tungsten/form';
import { LinkNode } from '@/components/tungsten/link';
import { MFAMethodsNode, QRCodeNode, RecoveryCodesNode } from '@/components/tungsten/mfa';
import { FieldsetLayout } from '@/components/tungsten/layouts/fieldset';
import { GridLayout } from '@/components/tungsten/layouts/grid';
import { GroupLayout } from '@/components/tungsten/layouts/group';
import { Section } from '@/components/tungsten/layouts/section';
import { TabLayout, TabsLayout } from '@/components/tungsten/layouts/tabs';
import { StepLayout, WizardLayout } from '@/components/tungsten/layouts/wizard';
import { BadgeCell, ColorCell, IconCell, ImageCell, TextCell } from '@/components/tungsten/table/cells';
import { DateRangeFilter, FormFilter, SelectFilter, TernaryFilter } from '@/components/tungsten/table/filters';
import { DataTable } from '@/components/tungsten/table/table';
import { ChartWidget, StatsWidget, TableWidget, WidgetsGrid } from '@/components/tungsten/widgets/widgets';

// Opt-in registry items, such as the rich editor (laravel tungsten:install
// --with rich-editor), each add a module to ./extras that exports the
// renderers it brings. Vite finds them at build time, so an app without
// them builds as if this line weren't here.
const extras = import.meta.glob<{ renderers: Record<string, AnyComponent> }>('./extras/*.ts', { eager: true });

/** renderers maps each node type the server sends to the component that draws it. */
export const renderers: Record<string, AnyComponent> = {
  ...Object.assign({}, ...Object.values(extras).map((m) => m.renderers)),
  form: SchemaForm,
  link: LinkNode,
  'mfa.qr-code': QRCodeNode,
  'mfa.recovery-codes': RecoveryCodesNode,
  'mfa.methods': MFAMethodsNode,
  error: ErrorPage,
  table: DataTable,
  infolist: Infolist,
  widgets: WidgetsGrid,
  'widget.stats': StatsWidget,
  'widget.chart': ChartWidget,
  'widget.table': TableWidget,
  'entry.text': TextEntryNode,
  'entry.icon': IconEntry,
  'entry.image': ImageEntry,
  'entry.color': ColorEntry,
  'entry.key-value': KeyValueEntry,
  'entry.repeatable': RepeatableEntry,
  'layout.section': Section,
  'layout.grid': GridLayout,
  'layout.group': GroupLayout,
  'layout.fieldset': FieldsetLayout,
  'layout.tabs': TabsLayout,
  'layout.tab': TabLayout,
  'layout.wizard': WizardLayout,
  'layout.step': StepLayout,
  'layout.actions': ActionsLayout,
  'field.text-input': TextInputField,
  'field.textarea': TextareaField,
  'field.select': SelectField,
  'field.toggle': ToggleField,
  'field.checkbox': CheckboxField,
  'field.radio': RadioField,
  'field.checkbox-list': CheckboxListField,
  'field.toggle-buttons': ToggleButtonsField,
  'field.date-time-picker': DateTimePickerField,
  'field.tags-input': TagsInputField,
  'field.key-value': KeyValueField,
  'field.color-picker': ColorPickerField,
  'field.hidden': HiddenField,
  'field.one-time-code': OneTimeCodeField,
  'field.text': TextEntry,
  'field.repeater': RepeaterField,
  'field.file-upload': FileUploadField,
  'column.text': TextCell,
  'column.badge': BadgeCell,
  'column.icon': IconCell,
  'column.boolean': IconCell,
  'column.image': ImageCell,
  'column.color': ColorCell,
  'filter.select': SelectFilter,
  'filter.ternary': TernaryFilter,
  'filter.date-range': DateRangeFilter,
  'filter.form': FormFilter,
};
