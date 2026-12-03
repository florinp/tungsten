import { defineAdmin } from '@tungsten-admin/core';
import { components as announcements } from '@/components/announcements/register';
import { RatingEntry } from '@/components/admin/rating-entry';
import { PostBoard } from '@/components/admin/post-board';
import { RatingField } from '@/components/admin/rating-field';
import { Version } from '@/components/admin/version';

// Your admin's custom components. Go refers to them by key, such as
// form.Custom("app.rating", "rating"), and they receive FieldProps;
// entry.Custom("app.rating-entry", "rating") gets the entry's node.
// A page or layout registered with its kind gets a warning in the console
// when Go uses the key as another kind.
//
// To replace a built-in renderer for every panel, override its node type:
//
//   overrides: { 'field.toggle': MyToggle },
export default defineAdmin({
  components: {
    // The announcements plugin's banner (laravel tungsten:plugin).
    ...announcements,
    'app.rating': RatingField,
    'app.rating-entry': RatingEntry,
    'app.post-board': { kind: 'page', component: PostBoard },
    'app.version': { kind: 'layout', component: Version },
  },
  overrides: {},
});
