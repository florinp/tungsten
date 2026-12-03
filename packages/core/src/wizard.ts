import { useState } from 'react';
import { belongsTo, errorPaths, formPath } from './form-state.js';
import { postJSON } from './http.js';
import { useShared, useWirePage } from './page.js';
import { fieldPaths, useSchemaFormState } from './schema-form.js';
import type { Node, StepRequest, WizardProps } from './wire.gen.js';

/**
 * useWizard steps through a wizard's steps. Before it leaves a step, next()
 * asks the server to validate the step's fields, and shows their errors
 * when they fail; the final submit validates everything again.
 */
export function useWizard(node: Node) {
  const ctx = useSchemaFormState();
  if (!ctx) throw new Error('Tungsten: render wizards inside a schema form.');
  const props = node.props as WizardProps;
  const steps = node.children ?? [];
  const page = useWirePage();
  const shared = useShared();
  const [current, setCurrent] = useState(Math.min(props.startOn ?? 0, Math.max(steps.length - 1, 0)));
  const [reached, setReached] = useState(current);
  const [checking, setChecking] = useState(false);

  const go = (index: number) => {
    setCurrent(index);
    setReached((r) => Math.max(r, index));
  };

  const next = async (): Promise<boolean> => {
    const step = steps[current];
    if (!step) return false;
    setChecking(true);
    try {
      const body: StepRequest = {
        route: page.route,
        pageKey: page.recordKey ?? '',
        signature: page.signature,
        schema: ctx.schema,
        step: step.id,
        state: ctx.state(),
        ...(ctx.mounted ? { mounted: ctx.mounted() } : {}),
      };
      const res = await postJSON<{ errors?: Record<string, string[] | string> }>(`${shared.panel.path}/-/validate-step`, body);
      const paths = fieldPaths(step.children);
      for (const name of errorPaths(ctx.form.formState.errors)) {
        if (belongsTo(name, paths)) ctx.form.clearErrors(name);
      }
      if (res.status === 422) {
        const errors = Object.entries(res.data?.errors ?? {});
        errors.forEach(([path, messages], i) => {
          const message = Array.isArray(messages) ? messages[0] : messages;
          ctx.form.setError(formPath(path, ctx.simple), { type: 'server', message }, { shouldFocus: i === 0 });
        });
        return false;
      }
      if (res.status >= 300) {
        console.warn(`Tungsten: validating the step answered ${res.status}.`);
        return false;
      }
      if (current < steps.length - 1) go(current + 1);
      return true;
    } finally {
      setChecking(false);
    }
  };

  return {
    steps,
    props,
    current,
    step: steps[current],
    isFirst: current === 0,
    isLast: current === steps.length - 1,
    checking,
    next,
    previous: () => current > 0 && go(current - 1),
    /** canGoTo reports whether the user may open the step at index directly. */
    canGoTo: (index: number) => props.skippable || index <= reached,
    goTo: (index: number) => (props.skippable || index <= reached) && go(index),
  };
}
