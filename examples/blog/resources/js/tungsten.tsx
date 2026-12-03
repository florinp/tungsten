import { defineAdmin } from '@tungsten-admin/core';
import { RatingEntry } from '@/components/admin/rating-entry';
import { RatingField } from '@/components/admin/rating-field';

// Your admin's custom components. Go refers to them by key, such as
// form.Custom("app.rating", "rating"), and they receive FieldProps;
// entry.Custom("app.rating-entry", "rating") gets the entry's node.
//
// To replace a built-in renderer for every panel, override its node type:
//
//   overrides: { 'field.toggle': MyToggle },
export default defineAdmin({
  components: {
    'app.rating': RatingField,
    'app.rating-entry': RatingEntry,
  },
  overrides: {},
});
