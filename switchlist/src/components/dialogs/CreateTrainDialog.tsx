import React, { useState } from 'react';
import {
  Button,
  Input,
  Dialog,
  Field,
  VStack,
} from '@chakra-ui/react';

interface CreateTrainDialogProps {
  onTrainCreated: (name: string) => void;
}

export const CreateTrainDialog: React.FC<CreateTrainDialogProps> = ({ onTrainCreated }) => {
  const [open, setOpen] = useState(false);
  const [name, setName] = useState('');
  const [isLoading, setIsLoading] = useState(false);

  const handleCreate = async () => {
    if (!name.trim()) return;
    
    setIsLoading(true);
    try {
      await onTrainCreated(name);
      setName('');
      setOpen(false);
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <>
      <Button colorPalette="blue" onClick={() => setOpen(true)}>
        Create Train
      </Button>

      <Dialog.Root open={open} onOpenChange={(details) => setOpen(details.open)}>
        <Dialog.Backdrop />
        <Dialog.Positioner>
          <Dialog.Content>
            <Dialog.Header>Create New Train</Dialog.Header>
            <Dialog.CloseTrigger />
            <Dialog.Body>
              <VStack gap={4}>
                <Field.Root>
                  <Field.Label>Train Name</Field.Label>
                  <Input
                    placeholder="e.g., Local Freight 42"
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

export default CreateTrainDialog;
