class Model:
    def __init__(self, **kwargs):
        self._model = None

    def load(self):
        pass

    def predict(self, model_input):
        return {"message": "Hello from Go SDK test!", "input": model_input}
