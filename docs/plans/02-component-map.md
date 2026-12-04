# 02: Component map

This map has one row per Filament UI component.

- **Sources:** Filament's inventory comes from research/filament.md §5–§16. shadcn component names and their dependencies come from research/shadcn.md §5 ("Component list"), §6 ("Forms") and §8.
- **Names:** Go constructors follow ADR-005. Wire types follow the ADR-001 namespaces `field.*`, `column.*`, `filter.*`, `entry.*`, `layout.*`, `action.*`, `widget.*`, `page.*` and `custom`.
- **Registry files:** each file listed here is a registry item installed under `resources/js/components/tungsten/` (ADR-003). The developer owns these files.

**Column legend:**

| Column | Meaning |
|---|---|
| **Gap?: none** | Stock shadcn components cover it directly. |
| **Gap?: composed recipe** | Built from several stock shadcn components, following a shadcn guide or recipe where one exists. |
| **Gap?: framework-built** | shadcn has no such component. We build a shadcn-style component (Tailwind, `cn`, tokens, `data-slot`) from stock primitives. |
| **Gap?: third-party** | Needs a library outside shadcn, named in the "Extra library" column. |
| **Status** | `v1`, or `later` as defined in `00-vision-and-scope.md`. |

Every field file renders inside the shared field wrapper (first row of section 1) and receives `FieldProps` from `@tungsten-admin/core` (ADR-004).

## 1. Form fields

| Filament component | Go constructor | Wire type | Registry file | shadcn components | Extra library | Gap? | Status |
|---|---|---|---|---|---|---|---|
| Common field chrome (label, helper text, hint, hint icon or tooltip, error, required mark, prefix and suffix, affix icons and actions) | Methods on `form.FieldBase[S]`: `.Label`, `.HelperText`, `.Hint`, `.Prefix`, `.Suffix`, `.PrefixIcon`, `.SuffixAction` | (part of every `field.*` node) | `fields/field-wrapper.tsx` | Field, FieldLabel, FieldDescription, FieldError, Input Group, Tooltip, Button | — | composed recipe | v1 |
| `TextInput` (text, email, tel, url, numeric, integer, step, min, max, datalist, autocomplete) | `form.TextInput(name)` with `.Email()`, `.Tel()`, `.URL()`, `.Numeric()`, `.Integer()`, `.Step(x)`, `.MinValue`, `.MaxValue` | `field.text-input` | `fields/text-input.tsx` | Input, Input Group | — | none | v1 |
| `TextInput::password()->revealable()` | `form.TextInput(name).Password().Revealable()` | `field.text-input` | `fields/text-input.tsx` | Input Group, Button | — | composed recipe | v1 |
| `TextInput::mask()` (Alpine mask, `RawJs`) | `.Mask("99/99/9999")` (pattern string, not JavaScript) | `field.text-input` | `fields/text-input.tsx` | Input | `imask` / `react-imask` (UNVERIFIED choice) | third-party | v1 |
| `TextInput::copyable()` | `.Copyable()` | `field.text-input` | `fields/text-input.tsx` | Input Group, Button, Tooltip | — | composed recipe | v1 |
| `Textarea` (rows, autosize) | `form.Textarea(name).Rows(n).Autosize()` | `field.textarea` | `fields/textarea.tsx` | Textarea | — | none | v1 |
| `Select` (static options, native) | `form.Select(name).Options(...)`; `.Native()` | `field.select` | `fields/select.tsx` | Select; Native Select when `.Native()` | — | none | v1 |
| `Select::searchable()`, `getSearchResultsUsing`, `relationship()`, `preload` | `.Searchable()`, `.Relationship("author", "name")`, `.OptionsFrom(fn)`; remote search through `GET /{panel}/-/options` | `field.select` | `fields/select.tsx` | Combobox | — | none | v1 |
| `Select::multiple()`, grouped options, `disableOptionWhen` | `.Multiple()`, `form.OptionGroup(...)`, `.DisableOptionWhen(cond)` | `field.select` | `fields/select.tsx` | Combobox (chips, groups, multiple; research/shadcn.md §8) | — | none | v1 |
| `Select::reorderable()` (multiple) | `.Reorderable()` | `field.select` | `fields/select.tsx` | Combobox chips | `@dnd-kit/sortable` | third-party | later |
| `Select::createOptionForm` / `editOptionForm` | `.CreateOptionForm(schema)` (a nested action modal) | `field.select` | `fields/select.tsx` | Combobox, Dialog | — | composed recipe | later |
| `MorphToSelect` | `form.MorphToSelect(name).Types(...)` | `field.morph-to-select` | `fields/morph-to-select.tsx` | Select + Combobox | — | composed recipe | later |
| `ModalTableSelect` / `TableSelect` | `form.TableSelect(name).Table(...)` | `field.table-select` | `fields/table-select.tsx` | Dialog, Table, Checkbox, Badge | — | framework-built | later |
| `Checkbox` (accepted, declined) | `form.Checkbox(name)`; `.Accepted()` | `field.checkbox` | `fields/checkbox.tsx` | Checkbox, Field (horizontal layout; prop name UNVERIFIED) | — | none | v1 |
| `Toggle` (on and off icons and colours) | `form.Toggle(name)`; `.OnColor(theme.Success)` | `field.toggle` | `fields/toggle.tsx` | Switch | — | none | v1 |
| `CheckboxList` (options, descriptions, columns, searchable, bulk toggle, relationship) | `form.CheckboxList(name).Options(...).Columns(n).Searchable().BulkToggleable().Relationship("tags", "name")` | `field.checkbox-list` | `fields/checkbox-list.tsx` | Checkbox, FieldSet, FieldLegend, Input (search), Button | — | composed recipe | v1 |
| `Radio` (options, descriptions, inline, boolean) | `form.Radio(name).Options(...).Inline()` | `field.radio` | `fields/radio.tsx` | Radio Group, Field | — | none | v1 |
| `ToggleButtons` (colours, icons, grouped, multiple) | `form.ToggleButtons(name).Options(...).Multiple()` | `field.toggle-buttons` | `fields/toggle-buttons.tsx` | Toggle Group, Toggle | — | none | v1 |
| `DatePicker` | `form.DatePicker(name).MinDate(t).MaxDate(t).DisplayFormat(...)` | `field.date-picker` | `fields/date-picker.tsx` | Popover, Calendar, Button (the shadcn Date Picker composition guide; research/shadcn.md §5) | `react-day-picker`, `date-fns` (pulled in by Calendar on base and radix; research/shadcn.md §5) | composed recipe | v1 |
| `DateTimePicker` | `form.DateTimePicker(name).Seconds(false).Timezone(...)` | `field.date-time-picker` | `fields/date-time-picker.tsx` | Popover, Calendar, Input (time part), Button | as Calendar | framework-built (shadcn has no time input) | v1 |
| `TimePicker` | `form.TimePicker(name)` | `field.time-picker` | `fields/time-picker.tsx` | Input (`type="time"`) in Input Group | — | framework-built | v1 |
| `DateTimePicker::native()` | `.Native()` | same types | same files | Input (`type="date"` / `"datetime-local"`) | — | none | v1 |
| `FileUpload` (multiple, previews, reorder, open and download, size and type rules) | `form.FileUpload(name).Disk("public").Directory("posts").Multiple().Image().MaxSize(kb)` | `field.file-upload` | `fields/file-upload.tsx` (opt-in item `@tungsten/field-file-upload`; ADR-003) | Button, Progress, Card, Item, Empty (drop zone) | `react-dropzone` (optional; ADR-015); `@dnd-kit/sortable` for reordering | framework-built | v1 |
| `FileUpload::avatar()` | `.Avatar()` | `field.file-upload` | `fields/file-upload.tsx` | Avatar, Button | — | framework-built | v1 |
| `FileUpload::imageEditor()` (crop, aspect ratios) | `.ImageEditor(...)` | `field.file-upload` | `fields/image-editor.tsx` | Dialog, Slider, Button | `react-easy-crop` (ADR-015) | third-party | later |
| `RichEditor` (Tiptap) | `form.RichEditor(name).Toolbar(...)` | `field.rich-editor` | `fields/rich-editor.tsx` + lazy `rich-editor-view.tsx` (opt-in `@tungsten/rich-editor`) | Toggle, Separator, Popover, Input, Button, Skeleton | `@tiptap/react`, `starter-kit`, `extensions` 3.35.1 | third-party | M12 |
| `MarkdownEditor` | `form.MarkdownEditor(name)` | `field.markdown-editor` | `fields/markdown-editor.tsx` + lazy `markdown-preview.tsx` (opt-in `@tungsten/markdown-editor`) | Textarea, Tabs (write and preview), Toggle, Popover | `react-markdown` 10.1.0 + `remark-gfm` for the preview | third-party | M12 |
| `CodeEditor` (language, wrap) | `form.CodeEditor(name).Language("json")` | `field.code-editor` | `fields/code-editor.tsx` + lazy `code-editor-view.tsx` (opt-in `@tungsten/code-editor`) | Skeleton | CodeMirror 6 core packages (`codemirror`, `@codemirror/*`), no React wrapper | third-party | M12 |
| `Repeater` (schema, add, delete, reorder, clone, collapsible, item label, min and max items) | `form.Repeater(name).Schema(...).Reorderable().Collapsible().ItemLabel(...)` | `field.repeater` | `fields/repeater.tsx` | Card, Button, Collapsible, Dropdown Menu (item actions), Alert Dialog (delete confirmation) | `@dnd-kit/sortable` for drag reordering; buttons work without it | framework-built | v1 |
| `Repeater::simple(Field)` | `form.Repeater(name).Simple(form.TextInput("value"))` | `field.repeater` | `fields/repeater.tsx` | Input Group, Button | — | framework-built | v1 |
| `Repeater::table([...])` (table repeater) | `.Table(...)` | `field.repeater` | `fields/repeater-table.tsx` | Table, Button | — | framework-built | later |
| `Repeater::relationship()` (has-many) | `.RelationshipOf[models.Comment]("comments")` (ADR-005, ADR-006) | `field.repeater` | `fields/repeater.tsx` | as above | — | framework-built | v1 |
| `Builder` (blocks, block picker, previews) | `form.Builder(name).Blocks(form.Block("heading").Schema(...))` | `field.builder` | `fields/builder.tsx` (opt-in `@tungsten/builder`) | Dropdown Menu (block picker), Collapsible, Button, Field | — (move buttons, no drag and drop yet) | framework-built | M12 |
| `TagsInput` (suggestions, separator, split keys, reorder) | `form.TagsInput(name).Suggestions(...).Separator(",")` | `field.tags-input` | `fields/tags-input.tsx` | Combobox (chips, multiple). Creatable values in Base UI Combobox are UNVERIFIED, so the fallback is Input Group + Badge | — | composed recipe | v1 |
| `KeyValue` (key and value labels, add, delete, reorder) | `form.KeyValue(name).KeyLabel(...).ValueLabel(...)` | `field.key-value` | `fields/key-value.tsx` | Table, Input, Button | — | framework-built | v1 |
| `ColorPicker` (hex, rgb, hsl) | `form.ColorPicker(name).Format(form.Hex)` | `field.color-picker` | `fields/color-picker.tsx` | Popover, Input Group, Button | `react-colorful` (UNVERIFIED choice; the fallback is native `<input type="color">`) | third-party | v1 |
| `Slider` (range, step, pips) | `form.Slider(name).Range(0, 100).Step(5)` | `field.slider` | `fields/slider.tsx` | Slider | — | none (pips are framework-built) | later |
| `OneTimeCodeInput` | `form.OneTimeCode(name).Length(6)` | `field.one-time-code` | `fields/one-time-code.tsx` | Input OTP | `input-otp` (dependency of the shadcn item) | none | M11 |
| `Hidden` | `form.Hidden(name)` | `field.hidden` | rendered by core (no markup) | — | — | none | v1 |
| `Placeholder` (deprecated) and primes `Text` / `Icon` / `Image` | `entry.Text("x").State("…")` etc. (`01-concept-map.md` §5) | `entry.*` | see section 4 | — | — | none | v1 |
| `ViewField`, `LivewireField`, `JsField` (v5) | `form.Custom("app.rating", name).Props(...)` | `custom` (component key `app.rating`) | developer file, registered in `resources/js/tungsten.tsx` | any | — | none | v1 |
| `SpatieMediaLibraryFileUpload`, `SpatieTagsInput` | none | — | — | — | — | dropped (PHP packages) | — |

## 2. Table columns, filters and table chrome

### Columns

| Filament component | Go constructor | Wire type | Registry file | shadcn components | Extra library | Gap? | Status |
|---|---|---|---|---|---|---|---|
| `TextColumn` (formatting, description, limit, wrap, size and weight, copyable, list display) | `t.Text(path)` with `.Description(fn)`, `.Limit(n)`, `.Wrap()`, `.Copyable()`, `.List()` | `column.text` | `columns/text.tsx` | Table cell, Tooltip, Button (copy) | — | none | v1 |
| `TextColumn::date/dateTime/since/time` | `t.DateTime(path)`, `.Since()`, `t.Date(path)` | `column.text` (formatted on the server, ADR-012) | `columns/text.tsx` | Tooltip (absolute time on hover) | — | none | v1 |
| `TextColumn::numeric/money` | `.Numeric()`, `.Money("EUR")` | `column.text` | `columns/text.tsx` | — | — | none | v1 |
| `TextColumn::badge()` / `BadgeColumn` (deprecated) | `t.Badge(path).Color(fn)` | `column.badge` | `columns/badge.tsx` | Badge | — | none | v1 |
| `TextColumn::markdown/html` | `.Markdown()` (rendered to sanitized HTML on the server) | `column.text` | `columns/text.tsx` | — | Go markdown and sanitizer (UNVERIFIED choice) | framework-built | later |
| `IconColumn` (icon per state, colours) | `t.Icon(path).Icons(map...)` | `column.icon` | `columns/icon.tsx` | Tooltip | `lucide-react` (style dependency of every shadcn item) | none | v1 |
| `IconColumn::boolean()` / `BooleanColumn` | `t.Boolean(path)` | `column.boolean` | `columns/boolean.tsx` | — | `lucide-react` | none | v1 |
| `ImageColumn` (circular, square, stacked, limit) | `t.Image(path).Circular().Stacked().Limit(3)` | `column.image` | `columns/image.tsx` | Avatar (circular and stacked), Aspect Ratio | — | none | v1 |
| `ColorColumn` | `t.Color(path)` | `column.color` | `columns/color.tsx` | Tooltip, Button (copy) | — | framework-built (a swatch is a styled span) | v1 |
| `SelectColumn` (editable) | `t.EditableSelect(path)` | `column.select` | `columns/select.tsx` | Select | — | none | later |
| `ToggleColumn` (editable) | `t.EditableToggle(path)` | `column.toggle` | `columns/toggle.tsx` | Switch | — | none | later |
| `TextInputColumn` (editable) | `t.EditableText(path)` | `column.text-input` | `columns/text-input.tsx` | Input | — | none | later |
| `CheckboxColumn` (editable) | `t.EditableCheckbox(path)` | `column.checkbox` | `columns/checkbox.tsx` | Checkbox | — | none | later |
| `ViewColumn` / custom `Column` | `t.Custom("app.key", path)` | `custom` | developer file | any | — | none | v1 |
| `ColumnGroup` (grouped headers) | `t.Group("Meta", cols...)` | `column.group` | `table/data-table.tsx` (header row span) | Table | — | framework-built | later |
| Layout columns (`Split`, `Stack`, `Panel`, `Grid`, `contentGrid`) | `t.Layout(...)` | `column.layout` | `table/card-grid.tsx` | Card, Collapsible | — | framework-built | later |
| `SpatieMediaLibraryImageColumn`, `SpatieTagsColumn` | none | — | — | — | — | dropped | — |

### Filters

| Filament component | Go constructor | Wire type | Registry file | shadcn components | Extra library | Gap? | Status |
|---|---|---|---|---|---|---|---|
| `Filter` (checkbox or toggle) with a query | `t.Filter(name).Query(func(q *model.Builder[T], on bool) *model.Builder[T])` | `filter.checkbox` | `filters/checkbox.tsx` | Checkbox or Switch, Field | — | none | v1 |
| `SelectFilter` (multiple, relationship, searchable) | `t.SelectFilter(path).Options(...).Multiple().Relationship(...)` | `filter.select` | `filters/select.tsx` | Select / Combobox | — | none | v1 |
| `TernaryFilter` | `t.TernaryFilter(path)` | `filter.ternary` | `filters/ternary.tsx` | Select (three options) | — | none | v1 |
| Date-range filter (Filament: a custom filter form with two DatePickers) | `t.DateRangeFilter(path)` | `filter.date-range` | `filters/date-range.tsx` | Popover, Calendar (range mode), Button | as Calendar | composed recipe | v1 |
| Custom filter form (`Filter::make()->schema([...])->query(fn ($q, $data))`) | `t.Filter(name).Schema(...).QueryWith(func(q, state schema.State) ...)` | `filter.form` | `filters/form.tsx` | renders the schema's fields | — | none | v1 |
| `TrashedFilter` | `t.TrashedFilter()` | `filter.ternary` | `filters/ternary.tsx` | Select | — | none | later (soft deletes) |
| `QueryBuilder` filter (constraints, operators, nesting) | `t.QueryBuilderFilter(...)` | `filter.query-builder` | `filters/query-builder.tsx` | Select, Combobox, Input, Button, Card, Dropdown Menu | — | framework-built | later |
| Filter indicators (removable chips) | automatic; `.IndicateUsing(fn)` | (part of `data.tables.<id>.state`) | `table/filter-indicators.tsx` | Badge, Button | — | composed recipe | v1 |
| Filter layouts (dropdown, modal, above content, …) | `t.FiltersLayout(table.FiltersPopover / table.FiltersAbove / table.FiltersSheet)` | (table prop) | `table/filters.tsx` | Popover, Sheet, Card, Button | — | composed recipe | v1 |

### Table chrome

| Filament component | Go constructor | Wire type | Registry file | shadcn components | Extra library | Gap? | Status |
|---|---|---|---|---|---|---|---|
| Table container (header, rows, striped, record URL, row click) | `table.Table[T]` | `page.list` body node `table` | `table/data-table.tsx` | Table (TableHeader, TableBody, TableRow, TableCell) | — | composed recipe (the shadcn Data Table guide without TanStack; ADR-006 §4) | v1 |
| Sortable column headers | `.Sortable()` | (column prop) | `table/sort-header.tsx` | Button (ghost), Dropdown Menu | — | composed recipe | v1 |
| Global search input | `.Searchable()` on columns | (table prop) | `table/toolbar.tsx` | Input Group | — | none | v1 |
| Per-column search | `.SearchableIndividually()` | (column prop) | `table/column-search.tsx` | Input | — | none | v1 |
| Pagination (pages, per page, extreme links, simple) | `t.PerPageOptions(...)`, `t.Pagination(table.Simple)` | (`meta` in the table prop) | `table/pagination.tsx` | Pagination, Native Select / Select | — | none | v1 |
| Row selection and bulk bar ("select all matching") | `t.BulkActions(...)` | (table prop) | `table/selection-bar.tsx` | Checkbox, Button, Button Group, Dropdown Menu | — | composed recipe | v1 |
| Column manager (toggleable columns) | `.Toggleable()` | (column prop) | `table/column-toggle.tsx` | Dropdown Menu (checkbox items) | — | none | v1 |
| List tabs (`getTabs()`) | `Tabs()` on the resource | (page prop) | `table/tabs.tsx` | Tabs, Badge | — | none | v1 |
| Empty state | `t.EmptyState(heading, description, icon)` + `t.EmptyStateActions(...)` | (table prop) | `table/empty.tsx` | Empty, Button | — | none | v1 |
| Loading state (deferred, polling) | automatic | — | `table/skeleton.tsx` | Skeleton, Spinner | — | none | v1 |
| Summaries row | `.Summarize(table.Sum(), ...)` | `column.*` summary | `table/summary-row.tsx` | Table (TableFooter) | — | framework-built | later |
| Grouping (group header rows, collapsible) | `t.Groups(...)` | (table prop) | `table/group-row.tsx` | Collapsible, Table | — | framework-built | later |
| Reorder rows (drag) | `t.Reorderable("sort")` | (table prop) | `table/reorder-handle.tsx` | Button | `@dnd-kit/sortable` | third-party | later |

## 3. Layout components

| Filament component | Go constructor | Wire type | Registry file | shadcn components | Extra library | Gap? | Status |
|---|---|---|---|---|---|---|---|
| `Grid` (columns, breakpoints, span, start, order) | `layout.Grid(cols).Schema(...)` | `layout.grid` | `layouts/grid.tsx` | — (Tailwind grid) | — | framework-built | v1 |
| `Flex` (v3 `Split`) | `layout.Flex(...)` | `layout.flex` | `layouts/flex.tsx` | — (Tailwind flex) | — | framework-built | v1 |
| `Fieldset` | `layout.Fieldset(legend)` | `layout.fieldset` | `layouts/fieldset.tsx` | FieldSet, FieldLegend | — | none | v1 |
| `Group` | `layout.Group(...)` | `layout.group` | `layouts/group.tsx` | — | — | none | v1 |
| `Section` (heading, description, icon, aside, collapsible, compact, header and footer actions) | `layout.Section(heading).Description(...).Collapsible().Aside().HeaderActions(...)` | `layout.section` | `layouts/section.tsx` | Card (header, title, description, content and footer parts; exact sub-component names UNVERIFIED), Collapsible | — | none | v1 |
| `Tabs` / `Tab` (icon, badge, vertical, persist in query string) | `layout.Tabs(layout.Tab("General").Schema(...))` | `layout.tabs` | `layouts/tabs.tsx` | Tabs, Badge | — | none | v1 |
| `Wizard` / `Step` (icons, skippable, start step, step validation) | `layout.Wizard(layout.Step("Details").Schema(...))` | `layout.wizard` | `layouts/wizard.tsx` | Button, Separator, Badge (step markers). shadcn has no stepper. | — | framework-built | v1 |
| `Callout` (info, success, warning, danger) | `layout.Callout(theme.Warning, title)` | `layout.callout` | `layouts/callout.tsx` | Alert (AlertTitle, AlertDescription) | — | none | v1 |
| `EmptyState` (schema component) | `layout.EmptyState(heading)` | `layout.empty-state` | `layouts/empty-state.tsx` | Empty | — | none | v1 |
| `Actions` (a row of actions inside a schema) | `layout.Actions(actions...)` | `layout.actions` | `layouts/actions.tsx` | Button Group / Button | — | none | v1 |
| `FusedGroup` (fused inputs) | `layout.Fused(...)` | `layout.fused` | `layouts/fused.tsx` | Button Group, Input Group | — | composed recipe | later |
| `Form` (in page content) | implicit: page forms and modal forms | — | `form/schema-form.tsx` | `<form>` + Field family | — | none | v1 |
| `EmbeddedSchema`, `EmbeddedTable` | none; fixed page layouts (`01-concept-map.md` §3) | — | — | — | — | dropped | — |
| `RenderHook` (outlet inside a schema) | `layout.Hook(hook.Name)` | `layout.hook` | rendered by core | — | — | none | v1 |
| `Livewire`, `View`, `Html`, `JsComponent` | `layout.Custom("app.key")` | `custom` | developer file | any | — | none | v1 |
| Prime `UnorderedList` | `entry.List(path)` | `entry.text` (list mode) | `entries/text.tsx` | — | — | none | v1 |

## 4. Infolist entries

| Filament component | Go constructor | Wire type | Registry file | shadcn components | Extra library | Gap? | Status |
|---|---|---|---|---|---|---|---|
| `TextEntry` (formatting like `TextColumn`, copyable, url) | `entry.Text(path)` | `entry.text` | `entries/text.tsx` | Field (label layout), Tooltip, Button (copy) | — | none | v1 |
| `TextEntry::badge()` | `entry.Badge(path).Color(...)` | `entry.badge` | `entries/badge.tsx` | Badge | — | none | v1 |
| `IconEntry`, `IconEntry::boolean()` | `entry.Icon(path)`, `entry.Boolean(path)` | `entry.icon`, `entry.boolean` | `entries/icon.tsx`, `entries/boolean.tsx` | Tooltip | `lucide-react` | none | v1 |
| `ImageEntry` | `entry.Image(path)` | `entry.image` | `entries/image.tsx` | Avatar, Aspect Ratio | — | none | v1 |
| `ColorEntry` | `entry.Color(path)` | `entry.color` | `entries/color.tsx` | Tooltip, Button | — | framework-built | v1 |
| `KeyValueEntry` | `entry.KeyValue(path)` | `entry.key-value` | `entries/key-value.tsx` | Table | — | none | v1 |
| `RepeatableEntry` (child schema, grid, table layout) | `entry.Repeatable(path).Schema(...)` | `entry.repeatable` | `entries/repeatable.tsx` | Card, Table (table layout) | — | composed recipe | v1 |
| `CodeEntry` (v4+, highlighted) | `entry.Code(path).Language("json")` | `entry.code` | `entries/code.tsx` | Code Block (research/shadcn.md §5; its highlighting engine is UNVERIFIED) | — | none | later |
| `ViewEntry` / custom `Entry` | `entry.Custom("app.key", path)` | `custom` | developer file | any | — | none | v1 |
| `SpatieMediaLibraryImageEntry`, `SpatieTagsEntry` | none | — | — | — | — | dropped | — |

## 5. Actions and modals

| Filament component | Go constructor | Wire type | Registry file | shadcn components | Extra library | Gap? | Status |
|---|---|---|---|---|---|---|---|
| Action trigger (button, link, icon button, badge; colour, size, outlined, tooltip, badge count) | `action.New(name)` / `t.Action(name)` + `.Button()`, `.Link()`, `.IconButton()`, `.Badge(n)` | `action.button` (variants in props) | `actions/trigger.tsx` | Button, Badge, Tooltip | — | none | v1 |
| `ActionGroup` (dropdown, button group, dividers) | `action.Group(actions...).Dropdown()` / `.ButtonGroup()` | `action.group` | `actions/group.tsx` | Dropdown Menu, Button Group, Separator | — | none | v1 |
| Modal (heading, description, icon, width, footer actions, sticky header) | `.Schema(...)`, `.ModalHeading(...)`, `.Modal(action.Width(...))` | `action.modal` (in the action node) | `actions/modal.tsx` | Dialog, Scroll Area, Button | — | none | v1 |
| Slide-over | `.SlideOver()` | `action.modal` (`variant: "sheet"`) | `actions/modal.tsx` | Sheet | — | none | v1 |
| Confirmation (`requiresConfirmation`) | `.RequiresConfirmation()` | `action.modal` (`variant: "confirm"`) | `actions/confirm.tsx` | Alert Dialog | — | none | v1 |
| Nested modal stack | automatic (ADR-007) | — | `actions/stack.tsx` | Dialog / Sheet / Alert Dialog layers | — | composed recipe | v1 |
| Wizard in a modal | `.Schema(layout.Wizard(...))` | `layout.wizard` | `layouts/wizard.tsx` | as Wizard | — | framework-built | later |
| `CreateAction` | `t.CreateAction()` (table header) / `action.Create()` (page header) | `action.button` | `actions/trigger.tsx` | Button | — | none | v1 |
| `EditAction` | `t.EditAction()` | `action.button` | `actions/trigger.tsx` | Button | — | none | v1 |
| `ViewAction` | `t.ViewAction()` | `action.button` | `actions/trigger.tsx` | Button | — | none | v1 |
| `DeleteAction` | `t.DeleteAction()` / `action.Delete()` | `action.button` + `confirm` | `actions/confirm.tsx` | Alert Dialog, Button (destructive) | — | none | v1 |
| `DeleteBulkAction` | `t.DeleteBulkAction()` | `action.button` | `table/selection-bar.tsx` | Alert Dialog | — | none | v1 |
| `ReplicateAction` | `t.ReplicateAction()` | `action.button` | `actions/trigger.tsx` | Button, Dialog | — | none | later |
| `ForceDeleteAction` / `RestoreAction` (+ bulk) | `t.ForceDeleteAction()`, `t.RestoreAction()` | `action.button` | `actions/trigger.tsx` | Alert Dialog | — | none | later (soft deletes) |
| `AttachAction` / `DetachAction` / `DetachBulkAction` | `t.AttachAction()`, `t.DetachAction()`, `t.DetachBulkAction()` | `action.button` | `actions/trigger.tsx` | Dialog, Combobox (record select), Alert Dialog | — | none | v1 |
| `AssociateAction` / `DissociateAction` / `DissociateBulkAction` | `t.AssociateAction()`, `t.DissociateAction()`, `t.DissociateBulkAction()` | `action.button` | `actions/trigger.tsx` | Dialog, Combobox, Alert Dialog | — | none | v1 |
| `ImportAction` (upload, column mapping, progress) | `action.Import[T](importer)` | `action.button` | `actions/import.tsx` | Dialog, file upload field, Select (column mapping), Progress | — | framework-built | later |
| `ExportAction` / `ExportBulkAction` (columns, formats) | `action.Export[T](exporter)` | `action.button` | `actions/export.tsx` | Dialog, Checkbox list, Radio Group | — | composed recipe | later |
| `SelectAction` | none | — | — | — | — | dropped (`01-concept-map.md` §8) | — |
| `BulkActionGroup` | `action.Group(bulk...)` in `t.BulkActions` | `action.group` | `actions/group.tsx` | Dropdown Menu | — | none | v1 |

## 6. Widgets and dashboard

| Filament component | Go constructor | Wire type | Registry file | shadcn components | Extra library | Gap? | Status |
|---|---|---|---|---|---|---|---|
| `StatsOverviewWidget` / `Stat` (value, description, icon, colour) | `widget.Stats(widget.Stat(label, value).Description(...).Icon(...).Color(...))` | `widget.stats` | `widgets/stats.tsx` | Card, Badge | — | composed recipe | v1 |
| `Stat::chart([...])` (sparkline) | `.Chart(values...)` | `widget.stats` | `widgets/stats.tsx` | Chart | `recharts` (via shadcn `chart`) | none | v1 |
| `ChartWidget` bar, line, pie, doughnut, radar, scatter | `widget.Chart(widget.Bar / Line / Pie / Doughnut / Radar / Scatter)` | `widget.chart` | `widgets/chart-view.tsx`, lazy (in `@tungsten/widgets`) | Chart (`ChartContainer`, `ChartTooltip`, `ChartTooltipContent`, `ChartLegend`, `ChartLegendContent`; verified in M7), Card | `recharts` (`LineChart`, `BarChart`, `AreaChart`, `PieChart`, `RadarChart`, `ScatterChart`) | none | v1 |
| `ChartWidget` polar area, bubble | `widget.PolarArea`, `widget.Bubble` | `widget.chart` | `widgets/chart.tsx` | Chart | `recharts`. Polar area has no direct Recharts equivalent; bubble via Scatter + ZAxis (both UNVERIFIED) | framework-built | later |
| Chart filter select / dashboard filters | `widget.Chart(...).Filters(...)`, `panel.DashboardFilters(...)` | `widget.chart` | `widgets/chart.tsx` | Select, Popover | — | none | later |
| `TableWidget` | `widget.Table(t)` | `widget.table` | `widgets/table.tsx` | Card + the table files | — | none | v1 |
| Custom widget (Blade, v5 JS) | `widget.Custom("app.key")` | `custom` | developer file | any | — | none | v1 |
| `AccountWidget` | `widget.Account()` | `widget.account` | `widgets/account.tsx` | Card, Avatar, Button | — | none | v1 |
| `FilamentInfoWidget` | none | — | — | — | — | dropped | — |
| Dashboard grid (columns, column span, sort, lazy) | `panel.Dashboard(widgets...).Columns(n)` | `page.dashboard` | `pages/dashboard.tsx` | Skeleton (deferred widget data) | — | framework-built (CSS grid) | v1 |

## 7. Panel shell and pages

| Filament component | Go constructor | Wire type | Registry file | shadcn components | Extra library | Gap? | Status |
|---|---|---|---|---|---|---|---|
| Sidebar (brand, groups, items, icons, active state, collapsible to icons) | `panel.Brand(...)`, `panel.NavigationGroups(...)` | `tungsten.navigation` (shared prop, not a node) | `shell/app-sidebar.tsx` | Sidebar (SidebarProvider, SidebarHeader, SidebarContent, SidebarGroup, SidebarMenu, SidebarMenuButton, SidebarRail) — the `sidebar-07` pattern | — | none | v1 |
| Collapsible navigation groups | `nav.Group(...).Collapsible()` | `tungsten.navigation` | `shell/nav-group.tsx` | Collapsible, SidebarGroup | — | none | v1 |
| Navigation badges | `NavigationBadge(...)` | `tungsten.badges` (deferred) | `shell/nav-group.tsx` | SidebarMenuBadge | — | none | v1 |
| Topbar (sidebar trigger, breadcrumbs, actions) | `panel.Layout(...)` | `tungsten.layout` | `shell/header.tsx` | SidebarTrigger, Separator, Breadcrumb | — | none | v1 |
| Breadcrumbs | automatic; `wire.Page.Breadcrumbs` | `page` prop | `shell/breadcrumbs.tsx` | Breadcrumb | — | none | v1 |
| User menu (profile, logout, custom items, theme switcher) | `panel.UserMenu(actions...)` | `tungsten.user` | `shell/user-menu.tsx` | Dropdown Menu, Avatar, SidebarFooter | — | none | v1 |
| Theme (dark mode) switcher | `theme.DarkModeSystem` | `tungsten.theme` | `shell/appearance.tsx` | Dropdown Menu (radio items) or Toggle Group | — | none | v1 |
| Locale switcher | `panel.Locales(...)` | `tungsten.locale` | `shell/locale-switcher.tsx` | Dropdown Menu | — | none | v1 |
| Page header (heading, subheading, header actions) | `wire.Page.Title`, `HeaderActions()` | `page` prop | `shell/page-header.tsx` | Button Group | — | composed recipe | v1 |
| Flash toasts | `notify.Success(...)` | `flash` page field | `shell/toaster.tsx` | Sonner | `sonner` (and `next-themes`, pulled in but unused; ADR-009) | none | v1 |
| Database notifications bell and panel | `panel.DatabaseNotifications()` | `tungsten.unread` | `shell/notifications.tsx` | Button, Badge, Sheet, Item, Scroll Area, Empty | — | composed recipe | later (ADR-014) |
| Global search | `panel.GlobalSearch()` | `/{panel}/-/search` JSON | `shell/global-search.tsx` | Command (dialog variant), Kbd | `cmdk` (dependency of shadcn Command) | none | later |
| Tenant menu and switcher | `panel.Tenancy(...)` | `tungsten.tenant` | `shell/tenant-menu.tsx` | Dropdown Menu, Combobox (more than 10 tenants), Avatar | — | none | later |
| Sub-navigation (record or cluster) | none in v1 | — | `shell/sub-navigation.tsx` | Tabs / SidebarMenuSub | — | none | later |
| Auth page layout (centred card) | page kind `auth` | `page.auth` | `pages/auth-layout.tsx` | Card | — | none (the `login-0x` blocks are a reference only) | v1 |
| Login, password request and reset, profile forms | built-in schema pages | `page.auth` / `page.form` | `pages/auth-layout.tsx` + the field files | Card, Field, Input, Checkbox, Button | — | none | v1 |
| MFA challenge and setup | `panel.MFA(...)` | `page.auth` | `pages/mfa.tsx` | Input OTP, Card, Button | `input-otp`; the QR code is an SVG drawn in Go with `rsc.io/qr` | third-party | M11: `mfa.tsx` (`mfa.qr-code`, `mfa.recovery-codes`, `mfa.methods`) and `fields/one-time-code.tsx`; the pages are `tungsten/Page` with `auth.mfa-*` kinds |
| Form-level error summary (errors without a visible field; ADR-004) | automatic | — | `form/form-errors.tsx` | Alert | — | none | v1 |
| Unsaved-changes alert | `panel.UnsavedChangesAlert()` | `tungsten` prop | `form/unsaved-guard.tsx` | Alert Dialog | — | none | v1 |
| Error page (403, 404, 500, 419) | `Registrar.Errors` render | `page.error` | `pages/error.tsx` | Empty, Button | — | none | v1 |
| Loading states (page progress, deferred props) | automatic | — | `shell/loading.tsx` | Skeleton, Spinner | — | none | v1 |
| The page entry | — | — | `resources/js/pages/tungsten/Page.tsx` + `page.tsx` dispatcher | — | — | none | v1 |

## Extra libraries

Every library outside stock shadcn items and their declared dependencies. Licences are as remembered and **UNVERIFIED** unless marked otherwise. They must be checked before each is added.

| Library | Needed for | Arrives through | Licence | Status |
|---|---|---|---|---|
| `react-hook-form` | Form state, field arrays, errors (ADR-004) | peer dependency of `@tungsten-admin/core` | MIT (UNVERIFIED) | v1 |
| `@inertiajs/react` 3.x | Router, `http`, deferred props, polling (ADR-001) | host app (starter kit) | MIT (UNVERIFIED) | v1 |
| `sonner` (+ `next-themes`) | Toasts | dependency of the shadcn `sonner` item (research/shadcn.md §5) | MIT (UNVERIFIED) | v1 |
| `react-day-picker`, `date-fns` | Date picker, date-range filter | dependency of the shadcn `calendar` item on base and radix (research/shadcn.md §5) | MIT (UNVERIFIED) | v1 |
| `recharts` (3.8.0 pinned by shadcn) | Charts and sparklines | dependency of the shadcn `chart` item (research/shadcn.md §5) | MIT (checked in its package.json, M7) | v1 |
| `cmdk` | Global search | dependency of the shadcn `command` item | MIT (UNVERIFIED) | later |
| `input-otp` | MFA codes | dependency of the shadcn `input-otp` item | MIT (M11: checked, 1.5.0) | M11 |
| `@dnd-kit/core`, `@dnd-kit/sortable` | Drag reordering of repeater and builder items, files, multi-select chips and table rows | our registry items; the shadcn `dashboard-01` block also uses `@dnd-kit` (research/shadcn.md §5, "Blocks") | MIT (UNVERIFIED) | v1 (repeater, optional) |
| `imask` / `react-imask` | Input masks | `fields/text-input.tsx` | MIT (UNVERIFIED) | v1. Alternative: a 100-line mask in core; open question below |
| `react-colorful` | Colour picker | `fields/color-picker.tsx` | MIT (UNVERIFIED) | v1 |
| `react-dropzone` | Drag-and-drop for uploads (optional) | `fields/file-upload.tsx` (ADR-015) | MIT (UNVERIFIED) | v1 |
| `react-easy-crop` | Image crop editor | opt-in item (ADR-015) | MIT (UNVERIFIED) | later |
| `@tiptap/react` + extensions | Rich editor | opt-in `@tungsten/rich-editor` (ADR-003) | MIT (M12: checked, 3.35.1; only the open-source StarterKit and Placeholder are used) | M12 |
| CodeMirror 6 | Code editor | opt-in `@tungsten/code-editor` (ADR-003) | MIT (M12: checked, `codemirror` 6.0.2, `@codemirror/view` 6.44.2) | M12 |
| `react-markdown`, `remark-gfm` | Markdown preview | opt-in `@tungsten/markdown-editor` | MIT (M12: checked, 10.1.0 and 4.0.1) | M12 |
| `goldmark`, `bluemonday` (Go) | Markdown rendering and HTML sanitizing on the server | package `richtext` | MIT and BSD-3-Clause (M12: checked, v1.8.7 and v1.0.27) | M12 |
| `rsc.io/qr` (Go) | TOTP setup: the QR code as SVG, drawn on the server | `mfa/qr.go` | BSD-3-Clause (M11: checked, v0.2.0) | M11 |
| `@tanstack/react-table` | **Not used in v1**; revisit for resizing, pinning or virtualization (ADR-006 §4) | — | MIT (UNVERIFIED) | later, if triggered |

## Stock shadcn items that `@tungsten/panel` depends on

These come from ADR-003 ("Registry structure") and are checked against the rows above:

`sidebar`, `button`, `input`, `textarea`, `field`, `input-group`, `select`, `native-select`, `combobox`, `checkbox`, `switch`, `radio-group`, `toggle-group`, `popover`, `calendar`, `dialog`, `alert-dialog`, `sheet`, `dropdown-menu`, `table`, `pagination`, `badge`, `card`, `tabs`, `separator`, `skeleton`, `tooltip`, `sonner`, `breadcrumb`, `avatar`, `command`, `scroll-area`, `label`, `collapsible`, `empty`, `spinner`, `kbd`, `chart`.

The rows above also need these items, which ADR-003's list does not name:

| Item | Needed by | Note |
|---|---|---|
| `alert` | `layouts/callout.tsx`, `form/form-errors.tsx` | v1 |
| `button-group` | Action groups, page header, selection bar | v1 |
| `progress` | File upload progress | v1. Could instead move to the opt-in `field-file-upload` item. |
| `item` | File list in uploads; notification list later | v1 |
| `aspect-ratio` | Image columns and entries | v1 (optional; plain CSS works) |
| `toggle` | Toggle buttons, rich editor toolbar | Already a registry dependency of `toggle-group` (research/shadcn.md §5), so no change is needed. |
| `slider`, `input-otp` | Slider field, MFA | later; opt-in items |

**Resolved:** `chart` (and therefore Recharts) is part of `@tungsten/panel`, because the stats-widget sparkline needs it. There is no separate chart item (ADR-003). The added items `alert`, `button-group`, `progress` and `item` are now in ADR-003's list.
