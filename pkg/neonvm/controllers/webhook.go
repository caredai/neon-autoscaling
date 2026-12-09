package controllers

// Wrapper around the default VirtualMachine/VirtualMachineMigration webhook interfaces so that the
// controller has a bit more control over them, without needing to actually implement that control
// inside of the apis package.

import (
	"context"
	"fmt"

	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/record"

	vmv1 "github.com/neondatabase/autoscaling/neonvm/apis/neonvm/v1"
	"github.com/neondatabase/autoscaling/pkg/util/stack"
)

// objectValidator is the validation that VirtualMachine and
// VirtualMachineMigration implement themselves; VMWebhook and
// VMMigrationWebhook wrap it (controller-runtime v0.20 dropped the
// webhook.Validator interface it used to satisfy).
type objectValidator interface {
	runtime.Object
	ValidateCreate() (admission.Warnings, error)
	ValidateUpdate(old runtime.Object) (admission.Warnings, error)
	ValidateDelete() (admission.Warnings, error)
}

var (
	_ objectValidator = (*vmv1.VirtualMachine)(nil)
	_ objectValidator = (*vmv1.VirtualMachineMigration)(nil)
)

func validateUpdate(
	ctx context.Context,
	cfg *ReconcilerConfig,
	recorder record.EventRecorder,
	oldObj runtime.Object,
	newObj interface {
		objectValidator
		metav1.Object
	},
) (admission.Warnings, error) {
	log := log.FromContext(ctx)

	namespacedName := client.ObjectKeyFromObject(newObj)
	_, skipValidation := cfg.SkipUpdateValidationFor[namespacedName]

	warnings, err := func() (w admission.Warnings, e error) {
		// if we plan to skip validation, catch any panics so that they can be ignored.
		if skipValidation {
			defer func() {
				if err := recover(); err != nil {
					e = fmt.Errorf("validation panicked with: %v", err)
					st := stack.GetStackTrace(nil, 1).String()
					log.Error(e, "webhook update validation panicked", "stack", st)
				}
			}()
		}

		return newObj.ValidateUpdate(oldObj)
	}()

	if err != nil && skipValidation {
		recorder.Event(
			newObj,
			"Warning",
			"SkippedValidation",
			"Ignoring failed webhook validation because of controller's '--skip-update-validation-for' flag",
		)
		log.Error(err, "Ignoring failed webhook validation")
		return warnings, nil
	}

	return warnings, err
}

// defaulterOptions make the defaulting webhooks always answer with the full
// patch between the request and the re-marshalled object, as
// controller-runtime v0.19 did. Since v0.20 the handler returns no patch when
// Default changes nothing, so the API server would see the object exactly as
// sent. That matters for MilliCPU: the CRD schema is int-or-string, and a
// fractional CPU such as `cpus.min: 0.25` is only valid after the webhook
// re-encodes it as "250m".
var defaulterOptions = []admission.DefaulterOption{admission.DefaulterRemoveUnknownOrOmitableFields}

type VMWebhook struct {
	Recorder record.EventRecorder
	Config   *ReconcilerConfig
}

func (w *VMWebhook) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr, &vmv1.VirtualMachine{}).
		WithDefaulter(w, defaulterOptions...).
		WithValidator(w).
		Complete()
}

var _ admission.Defaulter[*vmv1.VirtualMachine] = (*VMWebhook)(nil)

// Default implements admission.Defaulter
func (w *VMWebhook) Default(ctx context.Context, vm *vmv1.VirtualMachine) error {
	vm.Default()
	return nil
}

var _ admission.Validator[*vmv1.VirtualMachine] = (*VMWebhook)(nil)

// ValidateCreate implements admission.Validator
func (w *VMWebhook) ValidateCreate(ctx context.Context, vm *vmv1.VirtualMachine) (admission.Warnings, error) {
	return vm.ValidateCreate()
}

// ValidateUpdate implements admission.Validator
func (w *VMWebhook) ValidateUpdate(ctx context.Context, oldVM, newVM *vmv1.VirtualMachine) (admission.Warnings, error) {
	return validateUpdate(ctx, w.Config, w.Recorder, oldVM, newVM)
}

// ValidateDelete implements admission.Validator
func (w *VMWebhook) ValidateDelete(ctx context.Context, vm *vmv1.VirtualMachine) (admission.Warnings, error) {
	return vm.ValidateDelete()
}

type VMMigrationWebhook struct {
	Recorder record.EventRecorder
	Config   *ReconcilerConfig
}

func (w *VMMigrationWebhook) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr, &vmv1.VirtualMachineMigration{}).
		WithDefaulter(w, defaulterOptions...).
		WithValidator(w).
		Complete()
}

var _ admission.Defaulter[*vmv1.VirtualMachineMigration] = (*VMMigrationWebhook)(nil)

// Default implements admission.Defaulter
func (w *VMMigrationWebhook) Default(ctx context.Context, vmm *vmv1.VirtualMachineMigration) error {
	vmm.Default()
	return nil
}

var _ admission.Validator[*vmv1.VirtualMachineMigration] = (*VMMigrationWebhook)(nil)

// ValidateCreate implements admission.Validator
func (w *VMMigrationWebhook) ValidateCreate(ctx context.Context, vmm *vmv1.VirtualMachineMigration) (admission.Warnings, error) {
	return vmm.ValidateCreate()
}

// ValidateUpdate implements admission.Validator
func (w *VMMigrationWebhook) ValidateUpdate(ctx context.Context, oldVMM, newVMM *vmv1.VirtualMachineMigration) (admission.Warnings, error) {
	return validateUpdate(ctx, w.Config, w.Recorder, oldVMM, newVMM)
}

// ValidateDelete implements admission.Validator
func (w *VMMigrationWebhook) ValidateDelete(ctx context.Context, vmm *vmv1.VirtualMachineMigration) (admission.Warnings, error) {
	return vmm.ValidateDelete()
}
