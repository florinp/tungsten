# Subsystem: Forms

Form fields are the schema components that hold state (`schemas.md`). This document lists every v1 field with its Go builder methods, its wire props and the shadcn parts it renders with. It also covers the mechanics that cross the client/server boundary: relationship fields, the repeater and the staged file upload (ADR-015). Client-side state, errors and submission follow ADR-004. Server-side validation follows ADR-008.

**Status**

| Feature | Status | Reason |
|---|---|---|
| TextInput (incl. email, password, tel, url, numeric, mask), Textarea | v1 | 00 |
| Select: static, relationship, searchable, multiple | v1 | 00 |
| Checkbox, Toggle, Radio, CheckboxList, ToggleButtons | v1 | 00 |
| DateTimePicker, DatePicker, TimePicker | v1 | 00 |
| TagsInput, KeyValue, ColorPicker | v1 | 00 |
| FileUpload (staged; ADR-015) | v1 (M6) | 00 |
| Repeater (simple, schema, relationship) | v1 | 00 |
| Hidden, Placeholder (`form.Text`), Custom | v1 | 00 |
| `Select.CreateOptionForm` (create a related record from the select) | v1 (M6) | Very common in Filament admin apps; reuses the action modal stack |
| RichEditor (Tiptap), MarkdownEditor, CodeEditor | later | Heavy editors plus sanitizing (00) |
| Builder (block editor), Slider, image editor, direct-to-S3 upload | later | 00, ADR-015 |
| MorphToSelect, ModalTableSelect, OneTimeCodeInput | later | MorphToSelect needs morph metadata; the OTP input arrives with MFA |
| `afterStateUpdatedJs`, `hiddenJs`, Alpine masks | dropped | ADR-002 conditions and React components replace them |
| `ViewField` / `LivewireField` | dropped | `form.Custom(key, path)` with a registered React component |

## Responsibilities

- Provide field builders with typed methods (ADR-005 `FieldBase[S]` embedding).
- Serialize each field to a `wire.Node` with `type: "field.*"`, `path`, `props`, and `visible`/`disabled`/`required` conditions.
- Contribute validation rules (ADR-008 mapping table) and client hints (ADR-004).
- Implement per-field state hooks: `Default`, `FormatStateUsing`, `DehydrateStateUsing`, `Dehydrated(false)`, `Saved(false)`.
- Implement relationship loading and saving for relationship selects, checkbox lists, repeaters and file uploads.
- Serve searchable options at `GET /{panel}/-/options` and staged uploads at `/{panel}/-/uploads`.

**Not responsible for:** layout (`schemas.md`), submission and pipelines (`resources-and-pages.md`), or table cell editing (later, `tables.md`).

## Shared field API (every field)

```go
package form

type FieldBase[S any] struct {
	schema.ComponentBase[S]
	/* name, label, rules, hooks, ... */
}

func (b *FieldBase[S]) Label(s string) S                    // default: derived from name ("published_at" -> "Published at")
func (b *FieldBase[S]) LabelKey(k lang.Key) S               // translated per request (ADR-012)
func (b *FieldBase[S]) HiddenLabel() S
func (b *FieldBase[S]) HelperText(s string) S
func (b *FieldBase[S]) Hint(s string) S
func (b *FieldBase[S]) HintIcon(i icon.Name, tooltip string) S
func (b *FieldBase[S]) Placeholder(s string) S
func (b *FieldBase[S]) Default(v any) S                      // also func() T, evaluated per request (e.g. time.Now)
func (b *FieldBase[S]) DefaultUsing(fn func(c schema.Context) (any, error)) S
func (b *FieldBase[S]) Required() S
func (b *FieldBase[S]) RequiredWhen(c cond.Condition) S
func (b *FieldBase[S]) Disabled() S
func (b *FieldBase[S]) DisabledWhen(c cond.Condition) S
func (b *FieldBase[S]) DisabledUsing(fn func(c schema.Context) bool) S
func (b *FieldBase[S]) ReadOnly() S
func (b *FieldBase[S]) Autofocus() S
func (b *FieldBase[S]) Live(opts ...LiveOption) S            // OnBlur(), Debounce(d) (ADR-002)
func (b *FieldBase[S]) AfterStateUpdated(fn func(c schema.Context, set schema.Setter) error) S
func (b *FieldBase[S]) FormatStateUsing(fn func(c schema.Context, v any) (any, error)) S
func (b *FieldBase[S]) DehydrateStateUsing(fn func(c schema.Context, v any) (any, error)) S
func (b *FieldBase[S]) Dehydrated(on bool) S                 // false: validated, never saved
func (b *FieldBase[S]) SaveUsing(fn func(c schema.Context, rec any, v any) error) S
func (b *FieldBase[S]) Rules(rs ...validation.Rule) S         // any Laravel for Go rule
func (b *FieldBase[S]) ValidationMessage(rule, msg string) S
func (b *FieldBase[S]) Unique() S                            // model.Unique[T] with Ignore(record) on edit (ADR-008)

// Conditions on other fields (ADR-002).
func Field(path string) cond.Ref
func OnOperation(ops ...schema.Operation) cond.Condition
```

Shared wire props, from which every field's props extend:

```ts
export interface FieldBaseProps extends ComponentLayout {
    name: string; label: string; hiddenLabel: boolean;
    helperText?: string; hint?: string; hintIcon?: { icon: IconName; tooltip?: string };
    placeholder?: string; readOnly: boolean; autofocus: boolean;
    clientRules?: { required?: boolean; minLength?: number; maxLength?: number; min?: number; max?: number; pattern?: string }; // ADR-004
}
```

Every field component in the registry receives `FieldProps<P, V>` (ADR-004): `node`, `path`, `value`, `onChange`, `onBlur`, `id`, `disabled`, `readOnly`, `required`, `invalid`, `error` and `describedBy`. It wraps itself in `<FormField node={node}>`, a registry helper that renders shadcn `Field`, `FieldLabel`, `FieldDescription` and `FieldError` around the control.

## Field inventory (v1)

| Go constructor and key methods | Wire `type` and props (beyond `FieldBaseProps`) | shadcn / library | Gap |
|---|---|---|---|
| `form.TextInput(name)`: `.Email()`, `.Password().Revealable()`, `.Tel()`, `.URL()`, `.Numeric()`, `.Integer()`, `.Step(f)`, `.MinValue(x)`, `.MaxValue(x)`, `.MinLength(n)`, `.MaxLength(n)`, `.Prefix(s)`, `.Suffix(s)`, `.PrefixIcon(i)`, `.SuffixIcon(i)`, `.Mask(pattern)`, `.Autocomplete(s)`, `.Datalist(...string)`, `.Copyable()` | `field.text-input`: `{inputType: 'text'\|'email'\|'password'\|'tel'\|'url'\|'number', revealable, step?, min?, max?, prefix?, suffix?, prefixIcon?, suffixIcon?, mask?, autocomplete?, datalist?, copyable}` | `input`, `input-group` (affixes, reveal button, copy button) | **Mask:** shadcn has none. Use `react-imask` (version and maintenance UNVERIFIED) inside the registry `text-input.tsx`, loaded only when `mask` is set. The Go `Mask` pattern uses IMask syntax (`000-000`), and the server strips mask characters before validation with `.StripCharacters(...)` |
| `form.Textarea(name)`: `.Rows(n)`, `.Autosize()`, `.MinLength`, `.MaxLength` | `field.textarea`: `{rows, autosize, maxLength?}` | `textarea` | none |
| `form.Select(name)`: `.Options(...form.Option)`, `.OptionsFrom(fn)` + `.DependsOn(...)`, `.Relationship(rel, titleCol)`, `.Searchable()`, `.Preload()`, `.Multiple()`, `.Native()`, `.MinItems(n)`, `.MaxItems(n)`, `.AllowCustomValues()`, `.CreateOptionForm(cs...)` | `field.select`: `{options?: Option[], searchable, multiple, native, preload, optionsUrl?, minItems?, maxItems?, creatable?: WireNode /* action */}`. `Option = {value: string\|number, label: string, description?, disabled?, group?}` | Static and few: `select`. `.Native()`: `native-select`. Searchable, relationship or multiple: `combobox` (multiple renders chips with `badge`) | `combobox` multiple selection is assumed from the Base UI Combobox (research/shadcn.md §5); multi-select support on the radix and aria variants is UNVERIFIED, so CI per base checks it (ADR-003) |
| `form.Checkbox(name)`: `.Inline()`, `.Accepted()` | `field.checkbox`: `{inline}` | `checkbox`, `field` (horizontal orientation) | none |
| `form.Toggle(name)`: `.OnIcon(i)`, `.OffIcon(i)`, `.OnColor(c)`, `.Inline()` | `field.toggle`: `{onIcon?, offIcon?, onColor?}` | `switch` | none |
| `form.Radio(name)`: `.Options(...)`, `.Descriptions(map)`, `.Inline()`, `.Boolean()` | `field.radio`: `{options, inline}` | `radio-group`, `field` | none |
| `form.CheckboxList(name)`: `.Options(...)`, `.Relationship(rel, titleCol)`, `.Columns(n)`, `.Searchable()`, `.BulkToggleable()` | `field.checkbox-list`: `{options, columns, searchable, bulkToggleable}` | `checkbox`, `field` (`FieldSet`, `FieldGroup`), `input` (search), `button` (select all) | none |
| `form.ToggleButtons(name)`: `.Options(...)`, `.Colors(map)`, `.Icons(map)`, `.Multiple()`, `.Grouped()`, `.Inline()` | `field.toggle-buttons`: `{options (with color, icon), multiple, grouped}` | `toggle-group` | none |
| `form.DateTimePicker(name)`, `form.DatePicker(name)`, `form.TimePicker(name)`: `.Format(layout)` (storage, Go time layout), `.DisplayFormat(s)`, `.Seconds(bool)`, `.MinDate(t)`, `.MaxDate(t)`, `.DisabledDates(...)`, `.Timezone(tz)`, `.FirstDayOfWeek(d)`, `.Native()` | `field.date-time-picker`: `{mode: 'date'\|'time'\|'datetime', min?, max?, disabledDates?, seconds, timezone, firstDayOfWeek, displayFormat, native}`. Values are ISO-8601 strings on the wire | `popover` + `calendar` (the Date Picker composition guide; react-day-picker on base/radix, React Aria Calendar on aria; research/shadcn.md §5) + `input` (time) + `button` | Time selection: shadcn has no time picker. A framework-built `time-input.tsx` from `input-group` segments (or `input type="time"` with `.Native()`) |
| `form.TagsInput(name)`: `.Suggestions(...)`, `.Separator(s)` (store as a string), `.SplitKeys(...)`, `.Reorderable()` | `field.tags-input`: `{suggestions?, separator?, splitKeys}` | `input-group`, `badge` (chips), `combobox` when suggestions exist | **Gap:** framework-built `tags-input.tsx` |
| `form.KeyValue(name)`: `.KeyLabel(s)`, `.ValueLabel(s)`, `.Addable(bool)`, `.Deletable(bool)`, `.EditableKeys(bool)`, `.Reorderable()` | `field.key-value`: `{keyLabel, valueLabel, addable, deletable, editableKeys, reorderable}`. State is an object; the client edits it as `[{key, value}]` rows and converts back on change | `table`, `input`, `button` | **Gap:** framework-built `key-value.tsx` |
| `form.ColorPicker(name)`: `.Format(form.Hex\|form.RGB\|form.RGBA\|form.HSL)` | `field.color-picker`: `{format}` | `popover`, `input`, `button` | **Gap:** `react-colorful` (small, dependency-free; maintenance UNVERIFIED) in `color-picker.tsx` |
| `form.FileUpload(name)`: `.Disk(name)`, `.Directory(dir)`, `.Multiple()`, `.MaxFiles(n)`, `.MinFiles(n)`, `.Image()`, `.AcceptedTypes(...)`, `.MaxSize(kb)`, `.MinSize(kb)`, `.Reorderable()`, `.Downloadable()`, `.Openable()`, `.PreserveFilenames()`, `.Visibility(public\|private)`, `.DeleteReplaced(bool)` | `field.file-upload`: `{multiple, maxFiles?, accept?, maxSize?, image, reorderable, downloadable, openable, uploadUrl}`. State: an array of `{token?, path?, name, size, mime, url?}` | `button`, `progress`, `card`, `item`, `empty` (drop zone) | Drag and drop: `react-dropzone` is an optional dependency of the registry item (ADR-015). Without it, a click-to-select button |
| `form.Repeater(name)`: `.Schema(cs...)`, `.Simple(field)`, `.RelationshipOf[R](rel)`, `.OrderColumn(col)`, `.DefaultItems(n)`, `.MinItems(n)`, `.MaxItems(n)`, `.Addable(bool)`, `.Deletable(bool)`, `.Reorderable(bool)`, `.Cloneable()`, `.Collapsible()`, `.ItemLabel(path)`, `.Grid(n)`, `.AddLabel(s)` | `field.repeater`: `{simple, minItems?, maxItems?, addable, deletable, reorderable, cloneable, collapsible, itemLabelPath?, grid, addLabel}`. `node.children` is the **item template** with paths `items.*.x` | `card` (item), `button`, `collapsible`, `dropdown-menu` (item actions), `alert-dialog` (delete confirmation) | Reordering by drag: `@dnd-kit/sortable` (also used by shadcn's `dashboard-01` block; research/shadcn.md §5, "Blocks"). Up/down buttons are always present for keyboard users |
| `form.Hidden(name)` | `field.hidden`: `{}` | none (hidden input) | none |
| `form.Text(name)` (Filament's Placeholder): `.Content(s)`, `.ContentUsing(fn)` | `field.text`: `{content}` (display only, never dehydrated) | `field` (label and description styling) | none |
| `form.Custom(key, name)`: `.Props(any)` | `custom` with `component: key`, `path`. The props pass through | Developer's component from `defineAdmin({ components })` (ADR-003) | none |

`entry.*` components (`infolists.md`) can also sit in a form for read-only computed values, for example `entry.Text("total").StateFrom(...)` with `DependsOn` (ADR-002).

## Mechanics

### Relationship select (`belongs_to`)

- `form.Select("author_id").Relationship("author", "name")` validates at startup that `author` is a `belongs_to` relation of `T` in the field map (ADR-006 §2), and that `name` is a column of the related type.
- **Options:**
  - `Preload()` or fewer than 50 rows: options ship in the node.
  - `Searchable()`: the client calls `GET /{panel}/-/options?signature=…&field=form.author_id&q=…&page=1` through `useHttp` (research/inertia-client.md §5). The server rebuilds the schema, finds the field, authorizes `View` on the page, queries the related table with `WhereLike(titleCol, "%q%", false)` (https://laravel.com/go/docs/models#filtering-models), and applies the relation's `Query` modifier and the tenant scope. It returns at most 50 `{value, label}` pairs plus `hasMore`.
  - The label of the current value is sent with the field's props on edit, so it is never fetched separately.
- **Validation:** `model.Exists[R]()` scoped the same way (ADR-008).

### Many-to-many (`CheckboxList` or `Select().Multiple()` with `Relationship`)

- **Fill:** `model.Load(ctx, &rec, rel)` (https://laravel.com/go/docs/model-relationships#loading-into-models-you-already-have; src: model/load.go:97). The state is the list of related keys.
- **Save,** after the owner, in the same transaction: `model.Sync(ctx, &rec, rel, keys)` (src: model/attach.go:120; https://laravel.com/go/docs/model-relationships#attaching-and-syncing-join-rows). With pivot fields, `model.SyncWith`.

### Repeater

- **State:** an array of item objects. On the client, `useFieldArray({ name, keyName: '__key' })` gives stable React keys (ADR-004). `__key` is stripped before submit.
- `Simple(field)` stores an array of scalars. Core wraps each scalar as `{value}` for `useFieldArray` and unwraps it in `dehydrate()`.
- **Item template:** the node's `children` are rendered once per item. `path` placeholders `*` are replaced with the item index, and conditions with relative paths resolve inside the item (ADR-002).
- **Add, remove, clone and reorder** are client-only, with no request (ADR-002, "What goes where"). New items get each child's default from the template's props.
- **Server:**
  - validation uses `rule.Each` on the slice and nested struct fields in the synthesized target, so errors come back as `items.2.name` (ADR-008);
  - `MinItems` and `MaxItems` map to `rule.Min` and `rule.Max` on the slice.
- **Relationship** (`.RelationshipOf[models.Comment]("comments")`, a generic method; ADR-005, ADR-006 §5):
  - **Fill:** load the related rows with `model.Related[R, T](&rec, rel)`, ordered by `OrderColumn` when set (src: model/relation.go:973). Each item's state includes the related key under `id`.
  - **Save,** after the owner:
    1. delete the rows whose keys disappeared (through `model.Delete`, so hooks run);
    2. update the rows that still exist with their changed columns (`model.Update`);
    3. create new items with `model.CreateRelated(ctx, &rec, rel, &item)` (src: model/write.go:103);
    4. write `OrderColumn` from the array index.

    Keys posted for items are checked against the loaded set, so a client cannot update another owner's rows.

### File upload (ADR-015)

1. On select, the client uploads each file to `POST /{panel}/-/uploads` (multipart, with `signature` and `field`) using Inertia's HTTP client with `onUploadProgress` (research/inertia-client.md §5). The server validates with the field's rules, stores the file with `upload.Store(r, storage.Use(disk), "tungsten-tmp/<userID>")` (https://laravel.com/go/docs/filesystem#file-uploads), and returns `{token, name, size, mime, previewUrl}`. `previewUrl` is a `storage.TemporaryURL` (https://laravel.com/go/docs/filesystem#temporary-urls).
2. State holds `{token}` for new files and `{path}` for existing ones.
3. On save, after validation, each token is verified (HMAC, user, expiry). The file is moved to `Directory()` on `Disk()` with a generated name, and the final path goes into the record field: a string, or a `db.JSON[[]string]` for `Multiple()` (https://laravel.com/go/docs/models#json-columns). Replaced files are deleted when `DeleteReplaced` is true.
4. A scheduled task registered with `app.Schedule` prunes `tungsten-tmp/` after 24 hours (https://laravel.com/go/docs/packages#commands).

The request limit for the upload endpoint is set with `.Limits(web.Limits{Uploads: maxSize})` per field configuration. The default limits are a 2 MiB body and 16 MiB of uploads (https://laravel.com/go/docs/routing#request-limits).

## Server behaviour (per field, in lifecycle order)

1. **Startup:** validate that the name exists in `T`'s field map, unless the field is `Dehydrated(false)`, uses `SaveUsing`, or sits in an action or custom-page schema. Validate relation names and generated rules.
2. **Fill:** `Default`, or the record value → `FormatStateUsing` → relationship load.
3. **Render:** props, compiled conditions, `clientRules`, and the localized label.
4. **Eval:** `AfterStateUpdated`, `OptionsFrom` (ADR-002).
5. **Submit:** visibility → validate → `DehydrateStateUsing` → apply or `SaveUsing` → relationship save.

## Dependencies

- **Subsystems:** `schemas.md`, `resources-and-pages.md`, `actions.md` (`CreateOptionForm` opens an action modal), `theming-and-i18n.md` (labels, icons).
- **ADRs:** 002, 004, 005, 006, 008, 015.
- **Laravel for Go:**
  - `validation` and `rule` (https://laravel.com/go/docs/validation#rules)
  - `model.Unique`/`model.Exists` (https://laravel.com/go/docs/validation#database-records)
  - `model.Sync`, `model.Related`, `model.CreateRelated` (src as cited)
  - `upload.Store`, `storage` (https://laravel.com/go/docs/filesystem)
  - `str.Slug` (src: str/str.go:132)

## Testing

- `tungstentest`:
  - `Fill(tungstentest.State{...})`
  - `FillRepeater("items", tungstentest.State{...}...)`
  - `AddRepeaterItem("items")`
  - `Upload("avatar", tungstentest.File("a.png", bytes))` posts to `/-/uploads` and stores the token in state
  - `SearchOptions("author_id", "ann").AssertOptions("Ann Lee")`
  - `AssertFieldDisabled(path)`, `AssertFieldRequired(path)`
- Fakes: `storage` fakes for upload tests (research/laravel-go.md Part C, "Testing").
- Each registry field component gets a Vitest + Testing Library test in the framework repository, run against each base variant (ADR-003).

## Open questions

1. **Mask library: `react-imask` or a framework-built mask?** Recommended: `react-imask`, loaded only when used. Re-evaluate in M2 against bundle size.
2. **Should `Select` without `Searchable()` auto-switch to the combobox above N options?** Recommended: yes, above 10 options. Use `Native()` to force the native select.
3. **Should dates be stored as `time.Time` in the server's timezone or in UTC?** Recommended: UTC on the wire and in storage. Display in `Timezone()`, or the panel's `Timezone`, defaulting to the app config.
4. **Is ColorPicker worth a dependency?** Recommended: yes, `react-colorful` (about 3 KB), only in the opt-in `field-color-picker` registry item, which is not part of `@tungsten/panel` by default.
5. **Repeater item IDs in validation errors (index vs a stable key)?** Recommended: index (ADR-004). The client sends items in order, so the indexes agree.

## As built (M6)

- `form.Select(name).Relationship(rel, titleField)`: for a `belongs_to`, the field is named after the foreign key column's JSON name (`author_id`); with `Multiple()`, a `belongs_to_many` named after the relation. `Searchable()` without `Preload()` searches on the server through `/-/options` (50 options and `hasMore`), and the page ships only the chosen options. A relationship select that isn't searchable ships up to 1000 options. `OptionsQuery(fn, keyColumn, titleColumn)` is the same without a relation.
- `form.CheckboxList(name).Relationship(rel, titleField)` for a `belongs_to_many`.
- `form.Repeater(name).RelationshipOf[C](rel)` for a `has_many`, with `OrderColumn(col)`. Items keep the related record's key under `id` (`RepeaterProps.itemKey`); a cloned item drops it.
- `form.FileUpload(name)` with `Disk`, `Directory`, `Multiple`, `MinFiles`, `MaxFiles`, `Image`, `AcceptedTypes`, `MinSize`, `MaxSize` (kilobytes), `Reorderable`, `Downloadable`, `Openable`, `PreserveFilenames` and `DeleteReplaced` (ADR-015).
- The searchable select is a `Popover` with a search box and a listbox, and a multiple select shows chips. It uses no Base UI `Combobox`, so the Radix variant needs no other file.
- Core: `useFieldEndpoints`, `useOptionsSearch` (one request after 250 ms of typing, older requests aborted) and `useFileUpload`.

## As built (M12, first half)

These four fields render through opt-in registry items (`laravel tungsten:install --with <item>`, ADR-003). Without the item, the field renders a note naming the command.

| Go constructor and key methods | Wire `type` and props | Item and library |
|---|---|---|
| `form.RichEditor(name)`: `.Placeholder(s)`, `.Toolbar(buttons...)`, `.DisableToolbarButtons(...)`, `.MinLength(n)`, `.MaxLength(n)` | `field.rich-editor`: `{placeholder?, toolbar, maxLength?}`. The value is HTML; an empty document is `""` | `rich-editor`: Tiptap 3 (StarterKit, Placeholder), loaded lazily |
| `form.MarkdownEditor(name)`: `.Placeholder`, `.Toolbar`, `.DisableToolbarButtons`, `.Rows(n)`, `.MinLength`, `.MaxLength` | `field.markdown-editor`: `{placeholder?, toolbar, rows, maxLength?}` | `markdown-editor`: a textarea, `applyMarkdown` in the core for the toolbar, a preview tab with react-markdown (HTML skipped), loaded lazily |
| `form.CodeEditor(name)`: `.Language(wire.CodeJSON...)`, `.Wrap()`, `.LineNumbers(bool)`, `.Height(min, max)` | `field.code-editor`: `{language?, wrap, lineNumbers, minHeight, maxHeight}` | `code-editor`: CodeMirror 6 (`basicSetup`), each language loaded on first use, colours from the theme's variables |
| `form.Builder(name).Blocks(form.Block(name).Label/Icon/ItemLabel/MaxItems/Grid/Schema(...)...)`: `.MinItems`, `.MaxItems`, `.Addable`, `.Deletable`, `.Reorderable`, `.Cloneable()`, `.Collapsible()`, `.Collapsed()`, `.AddLabel(s)` | `field.builder` with one `builder.block` child per block: `{name, label, icon?, itemLabel?, maxItems?, columns}` | `builder`: `useBuilder` in the core; a menu to add, buttons to move, clone and delete, `Collapsible` items |

- **Sanitizing.** A field with `SanitizeState(any) any` (the rich editor) has its value cleaned when the form is dehydrated for saving, at any depth, including inside repeaters and blocks, and when a record's state is loaded into the edit form (`schema.Sanitize`, called by the resource). The allowlist is what the toolbar can make: paragraphs, headings, marks, lists, quotes, code, rules and links with http, https, mailto or relative URLs (`rel="nofollow noreferrer"` added). The toolbar also limits Tiptap's extensions, so pasted content keeps only what the buttons could have made.
- **Lengths.** The rich editor's `Required`, `MinLength` and `MaxLength` count the text of the sanitized HTML (`richtext.Length`), so `<p></p>` is empty and markup doesn't count. The markdown editor's lengths count the Markdown source. JSON code must parse (`rule.JSON`).
- **Builder data.** The value is a list of `{type, data}`. Block fields have paths such as `content.*.data.text` and are scoped to `content.N.data`, so conditions, `Get`/`Set` in hooks and live fields read their own block, and validation errors land at `content.N.data.text`. Each block's fields get IDs under `<builder>.*.<block>`, so two blocks may use the same field name. Dehydrating keeps only the declared fields of a known block; an unknown type, a non-object item or more blocks of a kind than its `MaxItems` fail on the builder itself. `Check` reports a builder without blocks and two blocks with one name.
- **Not built:** drag and drop (buttons, as in the repeater), block previews, images, tables and mentions in the rich editor, and server-side Markdown preview.
