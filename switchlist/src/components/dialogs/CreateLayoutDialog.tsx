import React, { useState } from 'react';
import {
  Button,
  Input,
  Dialog,
  Field,
  VStack,
} from '@chakra-ui/react';

interface CreateLayoutDialogProps {
  onLayoutCreated: (name: string) => void;
}

export const CreateLayoutDialog: React.FC<CreateLayoutDialogProps> = ({ onLayoutCreated }) => {
  const [open, setOpen] = useState(false);
  const [name, setName] = useState('');
  const [isLoading, setIsLoading] = useState(false);

  const handleCreate = async () => {
    if (!name.trim()) return;
    
    setIsLoading(true);
    try {
      await onLayoutCreated(name);
      setName('');
      setOpen(false);
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <>
      <Button colorPalette="blue" onClick={() => setOpen(true)}>
        Create a New Layout
      </Button>

      <Dialog.Root open={open} onOpenChange={(details) => setOpen(details.open)}>
        <Dialog.Backdrop />
        <Dialog.Positioner>
          <Dialog.Content>
            <Dialog.Header>Create New Layout</Dialog.Header>
            <Dialog.CloseTrigger />
            <Dialog.Body>
              <VStack gap={4}>
                <Field.Root>
                  <Field.Label>Layout Name</Field.Label>
                  <Input
                    placeholder="e.g., Vasona Branch Line"
                    value={name}
                    onChange={(e) => setName(e.target.value)}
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

export default CreateLayoutDialog;
