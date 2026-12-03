import { defineAdmin } from '@tungsten-admin/core';
import { RatingField } from '@/components/admin/rating-field';

// Your admin's custom components. Go refers to them by key, such as
// form.Custom("app.rating", "rating"), and they receive FieldProps.
//
// To replace a built-in renderer for every panel, override its node type:
//
//   overrides: { 'field.toggle': MyToggle },
export default defineAdmin({
  components: {
    'app.rating': RatingField,
  },
  overrides: {},
});
