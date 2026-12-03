import { defineAdmin } from '@tungsten-admin/core';

// Your admin's custom components. Go refers to them by key, such as
// form.Custom("app.rating", "score"); register the React component here:
//
//   components: { 'app.rating': RatingField },
//
// To replace a built-in renderer for every panel, override its node type:
//
//   overrides: { 'field.toggle': MyToggle },
export default defineAdmin({
  components: {},
  overrides: {},
});
