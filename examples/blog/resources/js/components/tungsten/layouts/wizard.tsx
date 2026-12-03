import { RenderNode, RenderNodes, useT, useWizard, type Node, type StepProps } from '@tungsten-admin/core';
import { CheckIcon } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { useFormChrome } from '@/components/tungsten/form';
import { gridClasses, gridItem } from '@/components/tungsten/lib/grid';
import { Icon } from '@/components/tungsten/lib/icons';

/**
 * WizardLayout shows one step at a time. Next asks the server to validate
 * the step first; the last step submits the form.
 */
export function WizardLayout({ node }: { node: Node }) {
  const wizard = useWizard(node);
  const chrome = useFormChrome();
  const t = useT();

  return (
    <Card>
      <CardContent className="flex flex-col gap-6">
        <ol className="flex flex-wrap gap-2 border-b pb-4">
          {wizard.steps.map((step, index) => {
            const props = step.props as StepProps;
            const state = index === wizard.current ? 'current' : index < wizard.current ? 'done' : 'todo';
            return (
              <li key={step.id}>
                <Button
                  type="button"
                  variant={state === 'current' ? 'secondary' : 'ghost'}
                  disabled={!wizard.canGoTo(index)}
                  aria-current={state === 'current' ? 'step' : undefined}
                  onClick={() => wizard.goTo(index)}
                  className="h-auto py-1.5"
                >
                  <span className="flex size-6 items-center justify-center rounded-full border text-xs">
                    {state === 'done' ? <CheckIcon className="size-3" /> : props.icon ? <Icon name={props.icon} className="size-3" /> : index + 1}
                  </span>
                  <span className="flex flex-col items-start text-start">
                    <span>{props.label}</span>
                    {props.description && <span className="text-xs font-normal text-muted-foreground">{props.description}</span>}
                  </span>
                </Button>
              </li>
            );
          })}
        </ol>
        {wizard.step && <RenderNode key={wizard.step.id} node={wizard.step} />}
        <div className="flex items-center gap-2">
          {!wizard.isFirst && (
            <Button type="button" variant="outline" onClick={wizard.previous}>
              {t('forms.wizard.previous')}
            </Button>
          )}
          {wizard.isLast ? (
            <Button type="submit" disabled={chrome.processing}>
              {wizard.props.submitLabel || chrome.submitLabel || t('forms.save')}
            </Button>
          ) : (
            <Button type="button" disabled={wizard.checking} onClick={() => void wizard.next()}>
              {t('forms.wizard.next')}
            </Button>
          )}
        </div>
      </CardContent>
    </Card>
  );
}

/** StepLayout is one step's grid of components. */
export function StepLayout({ node }: { node: Node }) {
  const props = node.props as StepProps;

  return (
    <div className={gridClasses(props.columns)}>
      <RenderNodes nodes={node.children} wrap={gridItem} />
    </div>
  );
}
