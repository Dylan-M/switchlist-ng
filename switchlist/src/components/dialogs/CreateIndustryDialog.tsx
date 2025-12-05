import React, { useState } from 'react';
import {
  Button,
  Input,
  Dialog,
  Field,
  VStack,
} from '@chakra-ui/react';

interface CreateIndustryDialogProps {
  onIndustryCreated: (name: string, carType: string) => void;
}

export const CreateIndustryDialog: React.FC<CreateIndustryDialogProps> = ({ onIndustryCreated }) => {
  const [open, setOpen] = useState(false);
  const [name, setName] = useState('');
  const [carType, setCarType] = useState('');
  const [isLoading, setIsLoading] = useState(false);

  const handleCreate = async () => {
    if (!name.trim() || !carType.trim()) return;
    
    setIsLoading(true);
    try {
      await onIndustryCreated(name, carType);
      setName('');
      setCarType('');
      setOpen(false);
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <>
      <Button colorPalette="blue" onClick={() => setOpen(true)}>
        Create Industry
      </Button>

      <Dialog.Root open={open} onOpenChange={(details) => setOpen(details.open)}>
        <Dialog.Backdrop />
        <Dialog.Positioner>
          <Dialog.Content>
            <Dialog.Header>Create New Industry</Dialog.Header>
            <Dialog.CloseTrigger />
            <Dialog.Body>
              <VStack gap={4}>
                <Field.Root>
                  <Field.Label>Industry Name</Field.Label>
                  <Input
                    placeholder="e.g., Steel Mill"
                    value={name}
                    onChange={(e) => setName(e.target.value)}
                  />
                </Field.Root>
                <Field.Root>
                  <Field.Label>Car Type Required</Field.Label>
                  <Input
                    placeholder="e.g., Gondola"
                    value={carType}
                    onChange={(e) => setCarType(e.target.value)}
                    onKeyPress={(e) => e.key === 'Enter' && handleCreate()}
                  />
                </Field.Root>
              </VStack>
            </Dialog.Body>
            <Dialog.Footer gap={2}>
              <Button variant="outline" onClick={() => setOpen(false)}>
                Cancel
              </Button>
              <Button colorPalette="blue" loading={isLoading} onClick={handleCreate}>
                Create
              </Button>
            </Dialog.Footer>
          </Dialog.Content>
        </Dialog.Positioner>
      </Dialog.Root>
    </>
  );
};

export default CreateIndustryDialog;
